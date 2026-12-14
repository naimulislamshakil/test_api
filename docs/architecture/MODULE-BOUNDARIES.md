# Module Boundaries

`shared` contains dependency-light contracts and build metadata. `engine` owns generation, rules, functional, security, performance, and execution orchestration. `local` owns loopback API and local policy; `cloud` owns remote auth/sync policy. `vault` owns encrypted local secrets; `queue` owns durable session state; `reporting` owns exports; `toolmanager` owns verified external tools. UI and infrastructure depend on APIs, never private storage. Cross-boundary calls use explicit interfaces and contracts.
