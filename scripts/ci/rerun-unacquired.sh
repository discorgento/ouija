#!/bin/sh
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Runs the failed jobs of a workflow run again when GitHub never gave them a
# usable machine, which happens with macOS: no machine at all, a job cancelled
# before it had one, or a Terminal that never answered before the test began.
# It does nothing when any job failed for another reason: a test that failed
# stays red. It tries up to five times, and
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

# attempt_jobs N: every job of attempt N of the run as "id conclusion started name",
# where started is "unstarted" when no runner took the job and no step of it ran.
attempt_jobs() {
  gh api --paginate "repos/$repo/actions/runs/$RUN_ID/attempts/$1/jobs?per_page=100" \
    --jq '.jobs[] | "\(.id) \(.conclusion) \(if (.runner_name // "") == "" and (.steps | length) == 0 then "unstarted" else "started" end) \(.name)"'
}

# failures ID: the failure annotations of a job, one per line. Notices and warnings
# are left out: GitHub adds a notice about macOS capacity to jobs that ran fine, and
# the mac screen test warns when the screen cannot be recorded.
failures() {
  gh api "repos/$repo/check-runs/$1/annotations" \
    --jq '.[] | select(.annotation_level == "failure") | .message'
}

# starved_before NAME: true when the job NAME had no machine in an earlier attempt
# of this run.
starved_before() {
  try=$((ATTEMPT - 1))
  while [ "$try" -ge 1 ]; do
    earlier=$(attempt_jobs "$try")
    while read -r earlier_id _ _ earlier_name; do
      [ "$earlier_name" = "$1" ] || continue
      case "$(failures "$earlier_id")" in *"was not acquired by Runner"*) return 0 ;; esac
    done <<EARLIER
$earlier
EARLIER
    try=$((try - 1))
  done
  return 1
}

# lost STARTED NAME NOTES: why the job never had a usable machine, or false when it
# may have failed for itself. Only these three exact signs count, so a failure of
# the code under test is never run again until it passes.
lost() {
  case "$3" in
    *"was not acquired by Runner"*)
      echo "no machine"
      return 0
      ;;
  esac
  # Run again by hand while macOS was short, the job comes back cancelled at once,
  # with no runner, no step and no note. A cancel by a newer run of the branch
  # carries "Canceling since a higher priority waiting request", so it does not
  # match, and the job must already have been left without a machine in this run.
  if [ "$1" = unstarted ] && [ -z "$3" ] && starved_before "$2"; then
    echo "cancelled before it had a machine"
    return 0
  fi
  # The mac screen test waits two minutes for Terminal to answer AppleScript before
  # it starts, and stops with this message when it never does: nothing of ouija ran
  # yet. The same wait later in the test, after ouija drove Terminal, says something
  # else and is left red. It counts only as the job's one failure: with the exit of
  # a second step, or any other error, something else failed too.
  steps=$(printf '%s\n' "$3" | grep -c '^Process completed with exit code ' || true)
  rest=$(printf '%s\n' "$3" | grep -v '^Process completed with exit code ' || true)
  if [ "$steps" -eq 1 ] && [ "$rest" = "Terminal does not answer Apple Events after two minutes, before the test began" ]; then
    echo "Terminal never answered"
    return 0
  fi
  return 1
}

jobs=$(attempt_jobs "$ATTEMPT")
unacquired=0
while read -r id conclusion started name; do
  [ -n "$id" ] || continue
  case "$conclusion" in success | skipped) continue ;; esac
  # These only say that another job did not pass.
  case "$name" in check | screen | "held back from users") continue ;; esac
  # Read apart from the test below: there a failed request would read as no note.
  notes=$(failures "$id")
  if why=$(lost "$started" "$name" "$notes"); then
    echo "$why: $name"
    unacquired=$((unacquired + 1))
  else
    echo "failed for another reason: $name. Nothing is run again."
    exit 0
  fi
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
