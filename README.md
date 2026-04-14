## Engineering Trade-offs

This project intentionally prioritizes clarity, correctness, and use of the Go standard library over feature completeness or maximum performance. Key trade-offs include:

### 1. Standard Library vs Frameworks

* **Decision**: Use only Go’s standard library (`net/http`, `html/template`, `image`)
* **Trade-off**:

  * Pros: Zero dependencies, full control, deep understanding of core primitives
  * Cons: More boilerplate, fewer abstractions compared to frameworks (e.g., routing, middleware)

### 2. Simplicity vs Feature Richness

* **Decision**: Focus on a minimal, functional UI and core ASCII conversion
* **Trade-off**:

  * Pros: Easier to reason about, maintain, and test
  * Cons: Lacks advanced features such as drag-and-drop upload, real-time preview, or user configuration

### 3. CPU Processing vs Preprocessing

* **Decision**: Perform ASCII conversion synchronously per request
* **Trade-off**:

  * Pros: Simple request lifecycle, no background workers or queues required
  * Cons: Increased latency for large images, no caching or reuse of previous computations

### 4. Accuracy vs Performance in Image Processing

* **Decision**: Use per-pixel grayscale conversion with contrast adjustment
* **Trade-off**:

  * Pros: Higher visual fidelity in ASCII output
  * Cons: More CPU-intensive compared to aggressive downsampling or approximations

### 5. In-Memory Processing vs Streaming

* **Decision**: Load and process images in memory
* **Trade-off**:

  * Pros: Simpler implementation and easier testing
  * Cons: Memory usage grows with image size; no streaming or chunk-based processing

### 6. Static Templates vs Client-side Rendering

* **Decision**: Render HTML on the server using `html/template`
* **Trade-off**:

  * Pros: No client-side JavaScript required, improved security and simplicity
  * Cons: Less dynamic UI, full page reload required for each request

### 7. Testing Depth vs Development Overhead

* **Decision**: Include unit, integration, benchmark, and golden file tests
* **Trade-off**:

  * Pros: High confidence in correctness and regression detection
  * Cons: Increased initial development time and maintenance of test artifacts

---

## Architecture Diagram

The application follows a simple layered architecture with clear separation of concerns.

```id="bqks7g"
                ┌───────────────────────────────┐
                │           Client              │
                │  (Browser / HTTP Request)     │
                └──────────────┬────────────────┘
                               │
                               ▼
                ┌───────────────────────────────┐
                │        HTTP Server            │
                │       (net/http)              │
                └──────────────┬────────────────┘
                               │
                ┌──────────────┴──────────────┐
                │                             │
                ▼                             ▼
     ┌─────────────────────┐      ┌─────────────────────┐
     │   Routing Layer     │      │   Static File Server │
     │  (ServeMux, 1.22)   │      │   (CSS, assets)      │
     └──────────┬──────────┘      └──────────┬──────────┘
                │                             │
                ▼                             ▼
     ┌─────────────────────┐      ┌─────────────────────┐
     │   HTTP Handlers     │      │   Static Responses   │
     │ (upload, index, 404)│      │                     │
     └──────────┬──────────┘      └─────────────────────┘
                │
                ▼
     ┌─────────────────────┐
     │  Image Processing   │
     │  (image.Decode)     │
     └──────────┬──────────┘
                │
                ▼
     ┌─────────────────────┐
     │ ASCII Conversion    │
     │ (grayscale + map)   │
     └──────────┬──────────┘
                │
                ▼
     ┌─────────────────────┐
     │ Template Rendering  │
     │ (html/template)     │
     └──────────┬──────────┘
                │
                ▼
     ┌─────────────────────┐
     │   HTTP Response     │
     │  (HTML + ASCII)     │
     └─────────────────────┘
```

---

## Request Flow

1. Client submits an image via HTTP POST (`/upload`)
2. Router directs request to the upload handler
3. Handler parses multipart form data
4. Image is decoded using the standard library
5. ASCII conversion is applied:

   * Grayscale conversion
   * Contrast adjustment
   * Character mapping
6. Result is injected into an HTML template
7. Server returns rendered HTML response to the client

---

## Design Characteristics

* **Stateless**: Each request is processed independently
* **Synchronous**: No background processing or job queues
* **Deterministic**: Same input produces identical ASCII output
* **Testable**: Clear boundaries allow isolated and integration testing

---

## Scalability Considerations

While the current design is suitable for small-scale usage, scaling would require:

* Request size limits and validation
* Image resizing before processing
* Caching of repeated inputs
* Worker pools or asynchronous processing
* Reverse proxy (e.g., load balancing)

---

## Security Considerations

* Input validation for uploaded files
* Restriction to supported image formats
* No execution of user-provided code
* Controlled memory usage within reasonable bounds

---
