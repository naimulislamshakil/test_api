# Threat Model

STRIDE is the approved model. Assets include credentials, tokens, tenant data, results, evidence, and execution control. Phase 1.2 mitigates local API abuse with loopback binding, strict Host/Origin checks, per-process bearer tokens, constant-time comparison, request limits, safe errors, redaction, and panic recovery. Remaining threats include renderer compromise, secret leakage, tenant breakout, malicious imports, SSRF, tool tampering, and unsafe testing; their future mitigations must be verified in later phases.
