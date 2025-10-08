# Observability & Monitoring Learning Project

Welcome to your hands-on journey to mastering observability and monitoring with Go!

## 🎯 Project Goal

Learn observability by building a **microservices-based Order Processing System** instrumented with:
- **OpenTelemetry** for data collection
- **Prometheus** for metrics storage
- **Tempo** for distributed tracing
- **Loki** for log aggregation
- **Grafana** for visualization

## 📚 Documentation

Start here:

1. **[PLAN.md](./PLAN.md)** - Complete phase-wise implementation plan
   - 10 phases from beginner to expert
   - Detailed tasks with code snippets
   - Folder structure and configurations
   - Expected deliverables for each phase

2. **[TOOL_NOTES.md](./TOOL_NOTES.md)** - Comprehensive tool documentation
   - OpenTelemetry concepts and Go SDK
   - Prometheus metrics and PromQL
   - Tempo distributed tracing
   - Loki log aggregation and LogQL
   - Grafana visualization and dashboards
   - OpenTelemetry Collector architecture

## 🚀 Quick Start

### Prerequisites

- Go 1.21+ installed
- Docker and Docker Compose installed
- Basic Go knowledge
- Text editor (VS Code recommended)

### Phase 1: Getting Started ✅ COMPLETE!

**See [PHASE1_COMPLETE.md](./PHASE1_COMPLETE.md) for what was built!**

1. ✅ Read the [PLAN.md](./PLAN.md) thoroughly
2. ✅ Review [TOOL_NOTES.md](./TOOL_NOTES.md) for tool concepts
3. ✅ Completed all Phase 1 tasks
4. **Next:** Start Phase 2 - OpenTelemetry Basics

**To test Phase 1:**
- See [PHASE1_TESTING.md](./PHASE1_TESTING.md) for detailed testing guide

### Project Structure (to be created)

```
observability/
├── services/
│   ├── api/                    # API gateway service
│   │   └── main.go
│   ├── inventory/              # Inventory management service
│   │   └── main.go
│   ├── payment/                # Payment processing service
│   │   └── main.go
│   └── shared/                 # Shared code
│       ├── models/
│       ├── telemetry/
│       └── logging/
├── configs/
│   ├── prometheus.yml
│   ├── tempo.yml
│   ├── loki-config.yml
│   ├── promtail-config.yml
│   └── otel-collector-config.yml
├── grafana/
│   ├── datasources/
│   │   └── datasources.yml
│   └── dashboards/
│       ├── metrics.json
│       ├── traces.json
│       └── logs.json
├── scripts/
│   └── load-test.sh
├── docs/
│   ├── METRICS.md
│   ├── TRACES.md
│   ├── LOGS.md
│   └── RUNBOOK.md
├── docker-compose.yml
├── go.mod
├── go.sum
├── .env
├── .gitignore
├── PLAN.md                     # Implementation plan
├── TOOL_NOTES.md               # Tool documentation
└── README.md                   # This file
```

## 📖 Learning Path

### Week 1-2: Foundation
- Build the sample application without observability
- Understand the business logic
- Set up basic OpenTelemetry instrumentation

### Week 3-4: Metrics & Tracing
- Implement all metric types (Counter, Gauge, Histogram)
- Add distributed tracing across services
- Set up Prometheus and Tempo

### Week 5-6: Logging & Visualization
- Implement structured logging
- Set up Loki for log aggregation
- Create Grafana dashboards with drilldowns

### Week 7-8: Advanced Topics
- Implement advanced patterns
- Optimize performance
- Learn best practices

### Week 9-10: Real-World Application
- Debug with observability tools
- Apply to your workflow engine

## 🛠️ Technology Stack

| Component | Purpose | Port |
|-----------|---------|------|
| API Service | Order processing + PostgreSQL | 8080 |
| Inventory Service | Stock management (in-memory) | 8081 |
| Payment Service | Payment processing (simulated) | 8082 |
| PostgreSQL | Order storage | 5432 |
| Prometheus | Metrics storage | 9090 |
| Tempo | Trace storage | 3200 |
| Loki | Log storage | 3100 |
| Promtail | Log shipper | 9080 |
| OTel Collector | Telemetry pipeline | 4317, 4318 |
| Grafana | Visualization | 3000 |

## 📊 What You'll Learn

### Observability Concepts
- The three pillars: Metrics, Traces, Logs
- Correlation and drilldowns
- Sampling strategies
- Cardinality management

### OpenTelemetry
- SDK initialization and configuration
- Manual and automatic instrumentation
- Context propagation
- Resource attributes

### Metrics
- Counter, Gauge, Histogram
- Labels and cardinality
- PromQL queries
- Alerting rules

### Distributed Tracing
- Spans and traces
- Trace context propagation
- Span attributes and events
- Root cause analysis

### Logging
- Structured logging with Zap
- Log levels and best practices
- Trace correlation
- LogQL queries

### Grafana
- Dashboard creation
- Panel types and queries
- Variables and transformations
- Drilldown configuration

## 💡 Tips for Success

1. **Follow the phases sequentially** - Each builds on the previous
2. **Understand before coding** - Read TOOL_NOTES.md first
3. **Test after each task** - Verify everything works
4. **Keep notes** - Document your learnings
5. **Ask questions** - Use me as your guide when stuck
6. **Experiment** - Try variations to deepen understanding

## 🎓 How to Use This Project

### Learning Mode (Recommended for Beginners)

1. Read the phase overview in PLAN.md
2. Read the task description
3. Try to implement it yourself
4. When stuck, ask for help with specific code
5. Test and verify
6. Move to next task

### Guided Mode (If You Need More Help)

1. Read the task in PLAN.md
2. Ask me for the complete code for that task
3. Implement and test
4. Make sure you understand what you implemented
5. Move to next task

## 📝 Example Workflow

```bash
# You read: Phase 1, Task 1.1
# Then you ask me:

"I'm starting Phase 1, Task 1.1. Can you help me with:
1. Creating the folder structure
2. Initializing the Go module
3. Setting up the basic README"

# I'll provide specific commands and code
# You implement, test, and move forward
```

## 🔍 What Makes This Project Great for Learning

✅ **Realistic**: Mirrors real-world microservices  
✅ **Complete**: Covers all observability aspects  
✅ **Progressive**: Starts simple, builds complexity  
✅ **Practical**: Hands-on with immediate feedback  
✅ **Transferable**: Skills apply directly to your workflow engine  

## 🎯 End Goal

By completing this project, you'll:
- Master OpenTelemetry in Go
- Understand all metric types and when to use them
- Create distributed traces across services
- Implement structured logging with trace correlation
- Build comprehensive Grafana dashboards
- Debug production issues using observability data
- Be ready to instrument your workflow engine

## 🚦 Getting Started

**Ready to begin?** 

1. Open [PLAN.md](./PLAN.md)
2. Read Phase 1 overview
3. Start with Task 1.1
4. When you need code, ask me!

**Example first question:**
> "I'm ready to start Phase 1, Task 1.1. Can you provide the commands to create the folder structure and initialize the Go module?"

---

**Let's build something amazing and learn observability the right way!** 🚀

---

## 📞 Need Help?

Just ask! I'm here to help with:
- Code for specific tasks
- Debugging issues
- Explaining concepts
- Best practices
- Architecture decisions

Start your questions with the Phase and Task number for context:
> "Phase 1, Task 1.2: How do I structure the HTTP server for the API service?"

Good luck on your observability journey! 🎉

