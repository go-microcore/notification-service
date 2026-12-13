# Microcore Notification Service

[![Build](https://github.com/go-microcore/notification-service/actions/workflows/release.yaml/badge.svg)](https://github.com/go-microcore/notification-service/actions/workflows/release.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Pulls](https://img.shields.io/docker/pulls/microcorelab/notification-service.svg)](https://hub.docker.com/r/microcorelab/notification-service)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Notification Service provides shared domain logic and infrastructure for Microcore Notification services. It centralizes common components such as database migrations, persistence adapters, and reusable internal services, ensuring consistent implementation across Notification components without coupling them to each other.

## Features

- Shared domain logic
  - Reusable domain components for Notification services
  - Consistent business rules across Notification components
- Database
  - Shared database schema and migrations
  - Common persistence adapters
- Infrastructure
  - Reusable internal services and utilities
  - Shared infrastructure components
- Architecture
  - No network or transport-specific implementation
  - No dependency on Notification service implementations
  - Designed to be shared by Notification services

## Documentation

[https://microcore.dev/services/notification/service](https://microcore.dev/services/notification/service)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore
