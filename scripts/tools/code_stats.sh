#!/usr/bin/env bash
set -euo pipefail

# scripts/tools/code_stats.sh
# Prints repository statistics (pretty) and optionally writes markdown.

# Optional: --md <path> to write markdown output
OUT_MD=""
if [[ ${1:-} == "--md" && -n ${2:-} ]]; then
  OUT_MD="$2"
fi

# Use numfmt for grouping if available
if command -v numfmt >/dev/null 2>&1; then
  USE_NUMFMT=1
else
  USE_NUMFMT=0
fi

format_num() {
  if [ "$USE_NUMFMT" -eq 1 ]; then
    printf "%s" "$1" | numfmt --grouping
  else
    printf "%s" "$1"
  fi
}

# gather stats
TOTAL_GO_FILES=$(find . -name "*.go" | wc -l | tr -d ' ')
TEST_GO_FILES=$(find . -name "*_test.go" | wc -l | tr -d ' ')
LOC_INCL=$(find . -name "*.go" -print0 | xargs -0 wc -l | tail -n1 | awk '{print $1}' | tr -d ' ')
LOC_EXCL=$(find . -name "*.go" -not -name "*_test.go" -print0 | xargs -0 wc -l | tail -n1 | awk '{print $1}' | tr -d ' ')
DOC_FILES=$(find docs -type f 2>/dev/null | wc -l | tr -d ' ')
DOC_LOC=$(find docs -type f -print0 2>/dev/null | xargs -0 wc -l 2>/dev/null | tail -n1 | awk '{print $1}' | tr -d ' ')
TEMPLATES_FILES=$(find templates -type f 2>/dev/null | wc -l | tr -d ' ')
TEMPLATES_LOC=$(find templates -type f -print0 2>/dev/null | xargs -0 wc -l 2>/dev/null | tail -n1 | awk '{print $1}' | tr -d ' ')
STATIC_FILES=$(find static -type f 2>/dev/null | wc -l | tr -d ' ')
STATIC_LOC=$(find static -type f -print0 2>/dev/null | xargs -0 wc -l 2>/dev/null | tail -n1 | awk '{print $1}' | tr -d ' ')
PACKAGES=$(find . -name "*.go" -exec dirname {} \; | sort -u | wc -l | tr -d ' ')
MIGRATIONS=$(ls migrations 2>/dev/null | wc -l | tr -d ' ')
TODO_COUNT=$(grep -R --line-number --exclude-dir=.git -I "TODO" . 2>/dev/null | wc -l | tr -d ' ')
TOTAL_FILES=$(find . -type f | wc -l | tr -d ' ')
TOTAL_LINES=$(find . -type f -print0 | xargs -0 wc -l | tail -n1 | awk '{print $1}' | tr -d ' ')
MEASURED_AT=$(date -u +"%Y-%m-%d %H:%M:%SZ")

# formatted numbers
GO_FILES_F=$(format_num "$TOTAL_GO_FILES")
TEST_FILES_F=$(format_num "$TEST_GO_FILES")
LOC_INCL_F=$(format_num "$LOC_INCL")
LOC_EXCL_F=$(format_num "$LOC_EXCL")
DOC_FILES_F=$(format_num "$DOC_FILES")
DOC_LOC_F=$(format_num "$DOC_LOC")
TEMPLATES_FILES_F=$(format_num "$TEMPLATES_FILES")
TEMPLATES_LOC_F=$(format_num "$TEMPLATES_LOC")
STATIC_FILES_F=$(format_num "$STATIC_FILES")
STATIC_LOC_F=$(format_num "$STATIC_LOC")
PACKAGES_F=$(format_num "$PACKAGES")
MIGRATIONS_F=$(format_num "$MIGRATIONS")
TODO_F=$(format_num "$TODO_COUNT")
TOTAL_FILES_F=$(format_num "$TOTAL_FILES")
TOTAL_LINES_F=$(format_num "$TOTAL_LINES")

# colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# If writing markdown, print an upfront header so the user sees where it's going
if [[ -n "$OUT_MD" ]]; then
  printf "\n%s\n" "========================================"
  printf "%b\n" "${GREEN}Writing snapshot to: ${YELLOW}${OUT_MD}${NC}"
  printf "%s\n\n" "----------------------------------------"
fi

# output
printf "%b\n" "${GREEN}📦 Go files: ${YELLOW}${GO_FILES_F}${NC}"
printf "%b\n" "${GREEN}🧪 Test files: ${YELLOW}${TEST_FILES_F}${NC}"
printf "%b\n" "${GREEN}🧮 LOC (incl tests): ${YELLOW}${LOC_INCL_F}${NC}"
printf "%b\n" "${GREEN}📄 LOC (excl tests): ${YELLOW}${LOC_EXCL_F}${NC}"
printf "%b\n" "${GREEN}📚 Doc files: ${YELLOW}${DOC_FILES_F}${NC}"
printf "%b\n" "${GREEN}📝 Doc LOC: ${YELLOW}${DOC_LOC_F}${NC}"
printf "%b\n" "${GREEN}🧩 Templates files: ${YELLOW}${TEMPLATES_FILES_F}${NC}"
printf "%b\n" "${GREEN}🧩 Templates LOC: ${YELLOW}${TEMPLATES_LOC_F}${NC}"
printf "%b\n" "${GREEN}🗂 Static files: ${YELLOW}${STATIC_FILES_F}${NC}"
printf "%b\n" "${GREEN}🗂 Static LOC: ${YELLOW}${STATIC_LOC_F}${NC}"

printf "\n"
printf "%b\n" "${GREEN}📦 Packages: ${YELLOW}${PACKAGES_F}${NC}"
printf "%b\n" "${GREEN}🗂 Migrations: ${YELLOW}${MIGRATIONS_F}${NC}"
printf "%b\n" "${GREEN}⚠️ TODOs: ${YELLOW}${TODO_F}${NC}"
printf "%b\n" "${GREEN}📁 Total files: ${YELLOW}${TOTAL_FILES_F}${NC}"
printf "%b\n" "${GREEN}📏 Total lines: ${YELLOW}${TOTAL_LINES_F}${NC}"
printf "%b\n" "${GREEN}⏱ Measured at (UTC): ${YELLOW}${MEASURED_AT}${NC}"

# optional markdown output
if [[ -n "$OUT_MD" ]]; then
  cat > "$OUT_MD" <<EOF
Codebase Stats

- Total Go files: $TOTAL_GO_FILES
- Test Go files: $TEST_GO_FILES
- LOC (including tests): $LOC_INCL
- LOC (excluding tests): $LOC_EXCL
- Doc files: $DOC_FILES
- Doc LOC: $DOC_LOC
- Templates files: $TEMPLATES_FILES
- Templates LOC: $TEMPLATES_LOC
- Static files: $STATIC_FILES
- Static LOC: $STATIC_LOC
- Packages: $PACKAGES
- Migrations: $MIGRATIONS
- TODOs: $TODO_COUNT
- Measured at (UTC): $MEASURED_AT

Notes

- "LOC" is a raw line count (includes comments and blank lines).
EOF
fi
