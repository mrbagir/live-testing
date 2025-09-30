# Live Testing

Live Testing is a tool designed to facilitate safe and controlled testing of API endpoints by redirecting requests from a production-like domain to a local development environment. This allows developers to validate changes and debug issues without affecting the actual production systems.

**Key Features:**
- Redirects specific API endpoints from a target domain to your local machine.
- Simple configuration using an `.ini` file.
- Easy integration with existing development workflows.
- Supports quick toggling between local and remote endpoints for efficient testing.

## How to Run

### 1. Create Configuration (`live-testing.ini`)

```ini
[Config]
print_config=true          # Display configuration before running
target_domain="bri.co.id"  # Set the target domain you want to inject
local_domain="localhost"   # Set the local domain as the injector

[Endpoints]
"/api/auth"=localhost:3015 # [endpoint]=[target_local_port]
```

Or you can create `live-testing.ini` from `live-testing.example.ini`


### 2. Run live-testing in terminal

```bash
make run
```

### 3. Add to PATH (Optional)

To make the `live-testing` command available globally, add its directory to your system `PATH`.

---

## Screenshot

![image.png](docs/image.png)