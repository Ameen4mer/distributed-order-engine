# Distributed Order Processing Engine

A high-concurrency, event-driven architecture designed to decouple high-volume API ingestion from database persistence using asynchronous message queuing.

## 🏗 Architecture
The system is designed to handle burst traffic without data loss or service degradation:

*   **API Gateway (Go/Gin):** Serves as the entry point, handles JSON validation, and publishes orders to Kafka.
*   **Message Broker (Apache Kafka):** Acts as the asynchronous buffer between ingestion and processing.
*   **Order Processor (Go):** Consumes events from Kafka and persists them to the database.
*   **Database (PostgreSQL):** Persistent storage for all processed orders.

## 🚀 Key Engineering Decisions
*   **Concurrency:** Utilized Go’s `goroutines` and `channel` primitives for high-performance non-blocking I/O.
*   **Decoupling:** Decoupled the API layer from the persistence layer using Kafka, ensuring the Gateway remains responsive even during database spikes.
*   **Resilience:** Containerised services orchestrated via Docker Compose, facilitating reproducible local development and environment parity.

## 🛠 Tech Stack
*   **Backend:** Go, Gin Framework
*   **Message Broker:** Apache Kafka, Zookeeper
*   **Database:** PostgreSQL 15
*   **Infrastructure:** Docker Compose

## 💻 How to Run
1. Clone this repository: `git clone https://github.com/[your-username]/distributed-order-engine.git`
2. Start the infrastructure: `docker-compose up --build`
3. Test the ingestion:
   ```bash
   curl -X POST http://localhost:8080/orders \
     -H "Content-Type: application/json" \
     -d '{"order_id":"ORD-3001","item":"Distributed Systems Book","quantity":1}'
   ```

## 📊 Future Roadmap
- [ ] Add JWT Authentication (Security Layer)
- [ ] Implement Prometheus/Grafana (Observability Layer)
- [ ] Migrate infrastructure to Terraform & Kubernetes (Production Grade)