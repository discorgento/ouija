#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Runs the failed jobs of a workflow run again when GitHub never gave them a
# machine, which happens with macOS. It does nothing when any job failed for
# another reason: a test that failed stays red. It tries up to five times, and
# waits longer before each one (WAIT_STEP seconds more, 10 minutes), as a
# shortage can last. Run by rerun.yml, and by hand:
# DRY_RUN=1 RUN_ID=123 ATTEMPT=1 sh scripts/ci/rerun-unacquired.sh (needs gh).
set -eu

repo="${GITHUB_REPOSITORY:-discorgento/ouija}"
: "${RUN_ID:?RUN_ID must name the workflow run}"
: "${ATTEMPT:?ATTEMPT must say which attempt of it ended}"

if [ "$ATTEMPT" -ge 6 ]; then
  echo "attempt $ATTEMPT: no more tries, this one is left as it is"
  exit 0
fi

jobs=$(gh api --paginate "repos/$repo/actions/runs/$RUN_ID/attempts/$ATTEMPT/jobs?per_page=100" \
  --jq '.jobs[] | select(.conclusion != "success" and .conclusion != "skipped") | "\(.id) \(.name)"')

unacquired=0
while read -r id name; do
  [ -n "$id" ] || continue
  # These only say that another job did not pass.
  case "$name" in check | screen | "held back from users") continue ;; esac
  notes=$(gh api "repos/$repo/check-runs/$id/annotations" --jq '.[].message')
  case "$notes" in
    *"was not acquired by Runner"*)
      echo "no machine: $name"
      unacquired=$((unacquired + 1))
      ;;
    *)
      echo "failed for another reason: $name. Nothing is run again."
      exit 0
      ;;
  esac
done <<LIST
$jobs
LIST

if [ "$unacquired" -eq 0 ]; then
  echo "no job was left without a machine"
  exit 0
fi
if [ -n "${DRY_RUN:-}" ]; then
  echo "would run the failed jobs of $RUN_ID again"
  exit 0
fi

# The first time at once, then 10, 20, 30 and 40 minutes.
wait=$(((ATTEMPT - 1) * ${WAIT_STEP:-600}))
if [ "$wait" -gt 0 ]; then
  echo "waiting ${wait}s before trying again"
  sleep "$wait"
fi

# What happened meanwhile.
run=$(gh api "repos/$repo/actions/runs/$RUN_ID" \
  --jq '"\(.run_attempt) \(.status) \(.event) \(.workflow_id) \(.head_repository.full_name) \(.head_branch)"')
read -r now status event workflow head branch <<RUN
$run
RUN
if [ "$now" != "$ATTEMPT" ] || [ "$status" != completed ]; then
  echo "run $RUN_ID was already started again"
  exit 0
fi
# In a pull request a run cancels the one before it, so running an old one again
# would cancel the run of a newer commit.
if [ "$event" = pull_request ]; then
  newest=$(gh api -X GET "repos/$repo/actions/workflows/$workflow/runs" \
    -f branch="$branch" -f event=pull_request -f per_page=100 \
    --jq "[.workflow_runs[] | select(.head_repository.full_name == \"$head\")][0].id")
  if [ "$newest" != "$RUN_ID" ]; then
    echo "run $newest is newer: $RUN_ID is left as it is"
    exit 0
  fi
fi

if said=$(gh run rerun "$RUN_ID" --failed --repo "$repo" 2>&1); then
  echo "running the failed jobs of $RUN_ID again"
  exit 0
fi
# Somebody pressed "Re-run" while this one waited for its turn: what was to be
# done is done.
case "$said" in
  *"already running"*) echo "run $RUN_ID is already running again" ;;
  *)
    echo "$said" >&2
    exit 1
    ;;
esac
