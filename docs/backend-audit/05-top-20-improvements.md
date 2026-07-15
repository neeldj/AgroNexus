# Top Highest Value Improvements

| Rank | Task ID | Task | Current | Target | Value Score / 100 | Primary Value | Why Now | Unlocks |
| ---: | ------- | ---- | ------: | -----: | ----------------: | ------------- | ------- | ------- |
| 1 | BACKEND-P1-001 | Secure APIs with JWT Middleware | 2 | 5 | 98 | Security | Exposes entire system if ignored | BACKEND-P0-001 |
| 2 | BACKEND-P0-001 | Enforce Resource Ownership (IDOR Prevention) | 1 | 5 | 95 | Data Integrity | Anyone can modify other farmers' data | None |
| 3 | BACKEND-P0-002 | Add Cryptographic Hashing to OTP Storage | 1 | 5 | 90 | Security | Plaintext OTP is a complete 2FA bypass | None |
| 4 | BACKEND-P0-003 | Enforce OTP Single-Use and Rate Limiting | 1 | 5 | 85 | Security | Protects against automated 2FA brute force | None |
| 5 | BACKEND-P1-003 | Extract Data Access into Repository Layer | 2 | 4 | 80 | Architecture | Decouples DB from business logic | BACKEND-P2-001 |
| 6 | BACKEND-P1-002 | Implement Refresh Token Rotation | 2 | 5 | 75 | Security | Mitigates token theft | None |
| 7 | BACKEND-P2-001 | Implement Transaction Boundaries | 1 | 5 | 70 | Reliability | Prevents DB corruption on partial failure | BACKEND-P4-001 |
| 8 | BACKEND-P4-001 | Implement Immutable Audit Logging | 0 | 4 | 65 | Compliance | Traceability for insurance actions | None |
| 9 | BACKEND-P3-001 | Enhance Server-Side Validation | 3 | 5 | 60 | Data Integrity | Protects domain constraints | None |
| 10 | BACKEND-P4-002 | Adopt Structured JSON Logging and Tracing | 1 | 4 | 55 | Observability | Enables cross-service debugging | None |

PRIORITIZATION_METHODOLOGY:
The prioritization was determined through a weighted evaluation model focusing heavily on mitigating immediate critical vulnerabilities (P0) and establishing fundamental architectural boundaries (P1). Security vulnerabilities with known exploits (IDOR, open APIs, plaintext secrets) were ranked highest due to their catastrophic potential in a production insurance domain. Architectural changes (Repository pattern, Transactions) were ranked immediately after security since they serve as prerequisites for complex future improvements (Audit Logging, Unit Testing). Enhancements to observability and edge-case data validation were placed lower as they represent iterative improvements upon a secured baseline.
