# Faktura XL Go API Client

Go client library for the [Faktura XL](https://www.fakturaxl.pl/) Polish accounting software API.

## Development

### Testing

Tests require an API key set via environment variable:

```bash
env 'AMWOLFF_GO-FAKTURAXL_TEST_API_KEY=your-api-key' go test -v ./...
```

**Important**: Tests run against the production API. Rate limits are enforced per-endpoint (1-10 seconds depending on operation).

### Linting

```bash
golangci-lint run
```

### Code Style

- Follow the workspace CLAUDE.md guidelines
- All XML field names use Polish naming to match the API
- Use `encoding/xml` struct tags for serialization
- Handle optional fields with pointers
- Use `Amount` (int64 grosze) for monetary values, not floats or strings
- Use `Quantity` (int64 millis) for quantities
