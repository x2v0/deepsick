cd ~/deepsick && (
  echo "=== ls ==="
  ls -la
  echo "=== cat AGENTS.md ==="
  cat AGENTS.md
  echo "=== cat GOALS.md ==="
  cat GOALS.md
  echo "=== cat STEPS.md ==="
  cat TEST.md
  cat STEPS.md
  echo "=== cat Makefile ==="
  cat Makefile
  echo "=== cat app/wta.yaml ==="
  cat app/wta.yaml
) 2>&1 | tee >(termux-clipboard-set)
