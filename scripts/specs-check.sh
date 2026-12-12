#!/usr/bin/env sh
# Fails when a spec file has no level-one title, a requirement (a ###
# heading) has no scenario or no SHALL or MUST, a scenario lacks WHEN
# before THEN, or the file names a lowercase-qualified identifier such as
# strings.TrimSpace: a library or internal function has no place in a
# behavior contract.

status=0

for file in "$@"; do
  if ! grep -q '^# ' "$file"; then
    echo "specs-check: $file has no level-one title" >&2
    status=1
  fi

  awk '
    function fail(message) {
      printf "specs-check: %s: %s\n", FILENAME, message > "/dev/stderr"
      failed = 1
    }
    function end_scenario() {
      if (scenario != "" && !then)
        fail("scenario \"" scenario "\" has no THEN")
      scenario = ""
      when = 0
      then = 0
    }
    function end_requirement() {
      end_scenario()
      if (requirement != "") {
        if (scenarios == 0)
          fail("requirement \"" requirement "\" has no scenario")
        if (!shall)
          fail("requirement \"" requirement "\" does not use SHALL or MUST")
      }
      requirement = ""
      scenarios = 0
      shall = 0
    }
    /^## / { end_requirement(); next }
    /^### / { end_requirement(); requirement = $0; next }
    /^#### / {
      end_scenario()
      if (requirement == "")
        fail("scenario \"" $0 "\" sits outside a requirement")
      scenarios++
      scenario = $0
      next
    }
    requirement != "" && scenario == "" && /SHALL|MUST/ { shall = 1 }
    /^- \*\*(WHEN|GIVEN)\*\*/ {
      if (scenario == "") fail("WHEN sits outside a scenario: " $0)
      when = 1
    }
    /^- \*\*THEN\*\*/ {
      if (scenario == "") fail("THEN sits outside a scenario: " $0)
      if (!when) fail("scenario \"" scenario "\" has THEN before WHEN")
      then = 1
    }
    END { end_requirement(); exit failed }
  ' "$file" || status=1

  hits=$(grep -nE '(^|[^A-Za-z0-9_])[a-z][A-Za-z0-9_]*\.[A-Z][A-Za-z0-9_]*' "$file")
  if [ -n "$hits" ]; then
    printf '%s\n' "$hits" \
      | sed 's/^/specs-check: /; s/$/ names a library or internal identifier/' >&2
    status=1
  fi
done

exit $status
