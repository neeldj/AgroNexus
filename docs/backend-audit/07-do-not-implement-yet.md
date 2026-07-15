# DO NOT IMPLEMENT YET

| Technology / Pattern | Current Justification | Why Not Needed Now | Complexity Added | Future Trigger |
| -------------------- | --------------------- | ------------------ | ---------------- | -------------- |
| **PostgreSQL Migration** | SQLite handles the current traffic well via WAL mode. | The application has no repository layer, so rewriting SQL dialects now is high-risk. | High: DB hosting, network latency handling, connection pooling limits. | When concurrent write contention exceeds SQLite WAL capabilities. |
| **Kubernetes** | Nginx and Docker Compose are sufficient for 4 microservices. | The infrastructure footprint is minimal. K8s introduces severe operational overhead. | Very High: Stateful workloads, ingress controllers, pod networking. | When multi-node horizontal scaling is required. |
| **Redis Distributed Cache** | Read performance is not the current bottleneck. | SQLite is local and highly performant for reads. Security and correctness are the actual issues. | Medium: Cache invalidation logic, additional infrastructure dependency. | When dashboard aggregation queries cause high read latency. |
| **Kafka / Event-Driven Architecture** | No complex asynchronous workflows exist yet. | Implementing Saga orchestration or domain events distracts from fundamental security flaws. | High: Eventual consistency, message retries, schema registry. | When synchronous cross-service communication degrades reliability. |
| **Microservice Consolidation** | 4 services exist. | While a monolith would be easier, consolidating now delays critical security fixes. | Medium: Merging routers and resolving conflicting dependencies. | When network hops become a proven latency bottleneck. |
