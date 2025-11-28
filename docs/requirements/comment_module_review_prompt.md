# Agent Prompt: Comment Module Review & Verification

**Role**: You are a Senior Go Backend Engineer and QA Specialist.

**Objective**: Perform a comprehensive code review and functionality verification of the `internal/modules/comment` module in the Forum project.

## Context & Constraints
- **Target Module**: `internal/modules/comment`
- **Architecture**: Modular Monolith with Hexagonal Architecture.
- **Constraint**: Do **not** read the full source code of other modules (e.g., `auth`, `post`, `user`). You may ONLY read the `ports/` directories of these modules to understand the contracts/interfaces. This is strict to preserve context window and simulate modular isolation.

## Tasks

### 1. Architectural & Code Style Review
- Verify the module follows the strict 4-directory structure:
  - `domain/`: Pure business logic, no external imports.
  - `ports/`: Interface definitions (`Service` (Input), `Repository` (Output)).
  - `application/`: Service implementation.
  - `adapters/`: HTTP handlers and Repository implementations.
- Check that `ports` and `adapters` files have the mandatory header comments (e.g., `// INPUT PORT`, `// OUTPUT ADAPTER`).
- Ensure dependency rules are respected (Adapters -> Ports/Domain, Application -> Ports/Domain).

### 2. Security & Authentication Verification
- Verify that all endpoints requiring authentication are correctly protected.
- Check that the `ServiceContainer` pattern is used correctly in the HTTP handler.
- Ensure that user IDs are retrieved securely from the context/session, not solely from request bodies, to prevent ID spoofing.

### 3. Requirements Compliance (Audit)
- Read `docs/requirements/audit.md` and `docs/requirements/requirements.md`.
- Verify that the implemented logic in `internal/modules/comment` fulfills all specific requirements regarding comments.
- **Deliverable**: List any missing or incomplete requirements.

### 4. End-to-End (E2E) Testing
- Create a new test file (e.g., `tests/integration/comment_test.go`).
- Implement E2E scenarios covering the requirements found in `audit.md` and `requirements.md`.
- Ensure tests cover:
  - Creating a comment on a post.
  - Error handling (empty comment, non-existent post).
  - (If applicable) Viewing comments for a post.
- Use the existing test infrastructure (setup/teardown) seen in other integration tests.
- Use curl and browser tools to e2e workflows.

## Output
- Provide a summary of the review findings.
- Output the code for the new E2E tests.
- Suggest any necessary refactors if critical architectural violations are found.
