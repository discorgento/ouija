// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

export type TabKind = 'zsh' | 'claude' | 'opencode' | 'codex';
export type AgentStatus = 'idle' | 'working' | 'done' | 'waiting' | 'error';
export type NotifyKind = 'done' | 'failed' | 'waiting';
export type DemoMode = 'term' | 'menu' | 'goto';
export type SceneKey = 'need' | 'pin' | 'close' | 'goto' | 'tab' | 'sound' | 'files' | 'changes' | 'docker' | 'replay';

export interface TermLinePart {
  text: string;
  cls?: string;
}

export type TermLine = TermLinePart[];

export interface DemoTab {
  id: number;
  kind: TabKind;
  name: string;
  lines: TermLine[];
  input: string;
  st: AgentStatus;
  pin: boolean;
}

export interface NotificationItem {
  id: number;
  k: NotifyKind;
  key: string;
  name: string;
  project: string;
  task: string;
  at: number;
}
