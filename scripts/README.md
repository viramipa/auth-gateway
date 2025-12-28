# Auth Gateway

[![Build Status](https://github.com/your-org/auth-gateway/actions/workflows/main.yml/badge.svg)](https://github.com/your-org/auth-gateway/actions/workflows/main.yml)
[![Coverage Status](https://coveralls.io/repos/github/your-org/auth-gateway/badge.svg?branch=main)](https://coveralls.io/github/your-org/auth-gateway?branch=main)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight and secure authentication gateway for your microservices.

## Overview

The Auth Gateway acts as a central point for authenticating and authorizing requests to your backend microservices. It provides a consistent and secure way to manage user authentication, authorization, and session management, reducing the complexity and security risks associated with implementing these features in each individual service.

## Features

*   **Authentication:** Supports various authentication methods, including JWT (JSON Web Tokens), OAuth 2.0, and API keys.
*   **Authorization:** Enforces authorization policies based on roles, permissions, and attributes.
*   **Session Management:** Manages user sessions and provides features like session timeout and renewal.
*   **Rate Limiting:** Protects your backend services from abuse and denial-of-service attacks.
*   **Request Logging:** Logs all incoming requests and authentication attempts for auditing and debugging purposes.
*   **Customizable Policies:** Allows you to define custom authentication and authorization policies to meet your specific requirements.
*   **Easy Integration:** Simple API and configuration options for seamless integration with your existing microservices.
*   **Open Source:** Licensed under the MIT license, allowing you to use, modify, and distribute the code freely.

## Getting Started

### Prerequisites

*   Go 1.20 or higher
*   Docker (optional, for containerized deployment)

### Installation

```bash
go install github.com/your-org/auth-gateway@latest
```

### Configuration

The Auth Gateway can be configured using a YAML file. A sample configuration file is provided below:

```yaml
# config.yaml
server:
  port: 8080
  address: 0.0.0.0

jwt:
  secret: "your-secret-key" # Replace with a strong, randomly generated key
  issuer: "auth-gateway"
  expiration: 3600 # seconds

authentication:
  methods:
    - jwt # Enable JWT authentication
    # - apiKey # Enable API key authentication (uncomment to enable)

authorization:
  policy_file: "policies.rego" # Path to the Rego policy file (OPA)

rate_limiting:
  enabled: true
  requests_per_minute: 100

logging:
  level: "info"
```

### Running the Gateway

```bash
auth-gateway --config config.yaml
```

### Example Usage

1.  **Authenticate a user:**
    (Assuming you have a user registration and login service)

    *   User logs in to your application.
    *   Your application sends the user's credentials to your authentication service.
    *   The authentication service authenticates the user and returns a JWT.

2.  **Send a request to a protected microservice:**

    *   The client includes the JWT in the `Authorization` header of the request:

        ```
        Authorization: Bearer <JWT>
        ```

    *   The Auth Gateway intercepts the request and validates the JWT.
    *   If the JWT is valid and the user is authorized to access the requested resource, the Auth Gateway forwards the request to the microservice.
    *   Otherwise, the Auth Gateway returns an error response.

## Documentation

Detailed documentation, including API reference and configuration options, can be found [here](docs/README.md).

## Contributing

We welcome contributions to the Auth Gateway project! Please see our [Contribution Guidelines](CONTRIBUTING.md) for more information.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## Support

For support, please open an issue on GitHub.