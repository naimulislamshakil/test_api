# Engine Architecture

The shared engine will separate generation, rules, functional, security, performance, and execution orchestration. Lightweight Go worker pools are bounded; heavy tests run isolated processes. The CLI reuses this engine. No engine behavior is implemented in Phase 1.1.
