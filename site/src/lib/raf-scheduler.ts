// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

export type FpsTier = 240 | 120 | 60;

export interface TierChangeInfo {
  tier: FpsTier;
  nativeHz: number;
  overloaded: boolean;
}

export interface ScheduledTask {
  id: string;
  isActive: () => boolean;
  step: (dtSec: number, tier: FpsTier) => void;
  render: () => void;
  onTierChange?: (info: TierChangeInfo) => void;
}

const WINDOW_SIZE = 20;
const MIN_CALIBRATION_SAMPLES = 12;
const DOWNGRADE_COOLDOWN_MS = 1500;
const RECOVERY_COOLDOWN_MS = 4000;
const OVERBUDGET_THRESHOLD = 16;
const RECOVERY_HEADROOM_FRAMES = 90;
const RATE_CONFIRM_FRAMES = 10;

function classifyTier(hz: number): FpsTier {
  if (hz >= 195) return 240;
  if (hz >= 100) return 120;
  return 60;
}

/**
 * Central requestAnimationFrame scheduler that adapts continuously to the
 * display's native VSync (60 / 90 / 120 / 144 / 165 / 240 Hz) using real dtSec
 * instead of locking fixed accumulator steps, and only engages an integer frame
 * divisor (240 -> 120 -> 60) + quality signal if JS/Canvas work exceeds budget.
 */
class RafScheduler {
  private tasks = new Map<string, ScheduledTask>();
  private rafId = 0;
  private running = false;
  private lastTs = 0;

  private nativeHz = 60;
  private acceptedNativeTier: FpsTier = 60;
  private pendingNativeTier: FpsTier | null = null;
  private pendingTierConfirmCount = 0;
  private tier: FpsTier = 60;
  private calibrated = false;
  private overloaded = false;

  private dtWindow: number[] = [];
  private frameDivisor = 1;
  private frameTick = 0;
  private pendingDtSec = 0;

  private avgWorkMs = 0;
  private overBudgetCount = 0;
  private underBudgetCount = 0;
  private lastTierChangeTs = 0;
  private visListenerAttached = false;

  getTier(): FpsTier {
    return this.tier;
  }

  getNativeHz(): number {
    return this.nativeHz;
  }

  isOverloaded(): boolean {
    return this.overloaded;
  }

  register(task: ScheduledTask): () => void {
    this.tasks.set(task.id, task);
    this.ensureVisibilityListener();
    if (task.isActive()) {
      this.wake();
    }
    return () => {
      this.tasks.delete(task.id);
      if (this.tasks.size === 0 || !this.hasActiveTasks()) {
        this.stop();
      }
    };
  }

  wake(): void {
    if (typeof window === 'undefined' || typeof document === 'undefined') return;
    if (document.visibilityState === 'hidden') return;
    if (this.running || !this.hasActiveTasks()) return;
    this.running = true;
    this.lastTs = 0;
    this.pendingDtSec = 0;
    this.frameTick = 0;
    this.rafId = window.requestAnimationFrame(this.onFrame);
  }

  private hasActiveTasks(): boolean {
    for (const task of this.tasks.values()) {
      if (task.isActive()) return true;
    }
    return false;
  }

  private stop(): void {
    if (!this.running) return;
    this.running = false;
    if (this.rafId) {
      window.cancelAnimationFrame(this.rafId);
      this.rafId = 0;
    }
    this.lastTs = 0;
    this.pendingDtSec = 0;
    this.frameTick = 0;
  }

  private ensureVisibilityListener(): void {
    if (this.visListenerAttached || typeof document === 'undefined') return;
    this.visListenerAttached = true;
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'hidden') {
        this.stop();
      } else {
        this.lastTs = 0;
        this.pendingDtSec = 0;
        if (this.hasActiveTasks()) {
          this.wake();
        }
      }
    });
  }

  private updateDisplayRate(rawDtMs: number, nowTs: number): void {
    if (rawDtMs < 2 || rawDtMs > 45) return;

    this.dtWindow.push(rawDtMs);
    if (this.dtWindow.length > WINDOW_SIZE) {
      this.dtWindow.shift();
    }
    if (this.dtWindow.length < MIN_CALIBRATION_SAMPLES) return;

    const sorted = this.dtWindow.slice().sort((a, b) => a - b);
    const p35 = sorted[Math.floor(sorted.length * 0.35)];
    const estimatedHz = Math.max(30, Math.min(360, Math.round(1000 / p35)));
    const nextNativeTier = classifyTier(estimatedHz);

    if (!this.calibrated) {
      this.calibrated = true;
      this.nativeHz = estimatedHz;
      this.acceptedNativeTier = nextNativeTier;
      this.applyTier(nextNativeTier, false, nowTs);
      return;
    }

    const prevHz = this.nativeHz;
    this.nativeHz = estimatedHz;

    if (nextNativeTier === this.acceptedNativeTier) {
      this.pendingNativeTier = null;
      this.pendingTierConfirmCount = 0;
      return;
    }

    // Large jump (e.g. moving window between monitors) switches immediately;
    // small threshold crossings (e.g. 90Hz -> 100Hz) confirm over sustained frames.
    if (Math.abs(estimatedHz - prevHz) >= 25) {
      this.acceptedNativeTier = nextNativeTier;
      this.pendingNativeTier = null;
      this.pendingTierConfirmCount = 0;
      this.frameDivisor = 1;
      this.avgWorkMs = 0;
      this.applyTier(nextNativeTier, false, nowTs);
      return;
    }

    if (this.pendingNativeTier === nextNativeTier) {
      this.pendingTierConfirmCount++;
    } else {
      this.pendingNativeTier = nextNativeTier;
      this.pendingTierConfirmCount = 1;
    }

    if (this.pendingTierConfirmCount >= RATE_CONFIRM_FRAMES) {
      this.acceptedNativeTier = nextNativeTier;
      this.pendingNativeTier = null;
      this.pendingTierConfirmCount = 0;
      this.frameDivisor = 1;
      this.avgWorkMs = 0;
      this.applyTier(nextNativeTier, false, nowTs);
    }
  }

  private applyTier(nextTier: FpsTier, overloaded: boolean, nowTs: number): void {
    const changed = this.tier !== nextTier || this.overloaded !== overloaded;
    this.tier = nextTier;
    this.overloaded = overloaded;
    this.overBudgetCount = 0;
    this.underBudgetCount = 0;
    this.lastTierChangeTs = nowTs;

    if (!changed) return;
    const info: TierChangeInfo = {
      tier: this.tier,
      nativeHz: this.nativeHz,
      overloaded: this.overloaded,
    };
    for (const task of this.tasks.values()) {
      task.onTierChange?.(info);
    }
  }

  private checkBudget(workMs: number, nowTs: number): void {
    if (!this.calibrated) return;

    const effectiveHz = Math.max(60, this.nativeHz / this.frameDivisor);
    const budgetMs = 1000 / effectiveHz;
    this.avgWorkMs = this.avgWorkMs === 0 ? workMs : this.avgWorkMs * 0.85 + workMs * 0.15;

    if (this.tier > 60 && nowTs - this.lastTierChangeTs >= DOWNGRADE_COOLDOWN_MS) {
      if (this.avgWorkMs > budgetMs * 0.78 || workMs > budgetMs * 1.15) {
        this.overBudgetCount++;
      } else if (this.overBudgetCount > 0) {
        this.overBudgetCount--;
      }

      if (this.overBudgetCount >= OVERBUDGET_THRESHOLD) {
        this.frameDivisor = Math.min(4, this.frameDivisor * 2);
        const nextTier: FpsTier = this.tier === 240 ? 120 : 60;
        this.avgWorkMs = 0;
        this.applyTier(nextTier, true, nowTs);
        return;
      }
    }

    // Recovery path after transient load subsides
    if (this.overloaded && this.frameDivisor > 1 && nowTs - this.lastTierChangeTs >= RECOVERY_COOLDOWN_MS) {
      const targetDivisor = Math.max(1, this.frameDivisor / 2);
      const targetHz = Math.max(60, this.nativeHz / targetDivisor);
      const targetBudgetMs = 1000 / targetHz;
      if (this.avgWorkMs < targetBudgetMs * 0.45 && workMs < targetBudgetMs * 0.65) {
        this.underBudgetCount++;
      } else {
        this.underBudgetCount = 0;
      }

      if (this.underBudgetCount >= RECOVERY_HEADROOM_FRAMES) {
        this.frameDivisor = targetDivisor;
        const restoredTier: FpsTier =
          this.frameDivisor === 1
            ? this.acceptedNativeTier
            : this.acceptedNativeTier === 240 && this.frameDivisor === 2
              ? 120
              : 60;
        this.applyTier(restoredTier, this.frameDivisor > 1, nowTs);
      }
    }
  }

  private onFrame = (ts: number): void => {
    if (!this.running) return;
    if (!this.hasActiveTasks()) {
      this.stop();
      return;
    }

    if (this.lastTs === 0) {
      this.lastTs = ts;
      this.rafId = window.requestAnimationFrame(this.onFrame);
      return;
    }

    const rawDtMs = ts - this.lastTs;
    this.lastTs = ts;

    // Ignore tab-resume or extreme stalls while still advancing throttled mobile frames
    if (rawDtMs <= 0 || rawDtMs > 1000) {
      this.rafId = window.requestAnimationFrame(this.onFrame);
      return;
    }

    this.updateDisplayRate(rawDtMs, ts);

    const clampedDtSec = Math.min(rawDtMs, 50) / 1000;
    this.pendingDtSec += clampedDtSec;
    this.frameTick++;

    if (this.frameDivisor > 1 && this.frameTick % this.frameDivisor !== 0) {
      this.rafId = window.requestAnimationFrame(this.onFrame);
      return;
    }

    const stepDtSec = Math.min(this.pendingDtSec, 0.05);
    this.pendingDtSec = 0;

    const workStart = performance.now();
    for (const task of this.tasks.values()) {
      // A task that throws leaves the loop alone: otherwise the frame would end
      // without asking for the next one while running stays true, and every
      // animation of the page would freeze until a reload.
      try {
        if (task.isActive()) {
          task.step(stepDtSec, this.tier);
          task.render();
        }
      } catch (err) {
        this.tasks.delete(task.id);
        console.error(`raf task ${task.id} failed and was stopped`, err);
      }
    }
    const workMs = performance.now() - workStart;

    this.checkBudget(workMs, ts);

    if (this.hasActiveTasks()) {
      this.rafId = window.requestAnimationFrame(this.onFrame);
    } else {
      this.stop();
    }
  };
}

export const rafScheduler = new RafScheduler();
