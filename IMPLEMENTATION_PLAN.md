# Azath Core Foundation Implementation Plan

## Architecture Overview

Building a scalable, tier-aware secret scanner for 50k+ users with:
- Clean tier system (CORE/PRO/ENTERPRISE)
- Feature flag management
- Pluggable pattern architecture
- Structured logging and telemetry
- Performance profiling hooks
- Thread-safe operations

## Implementation Order

1. **internal/tier/tier.go** - Tier management system
2. **internal/features/features.go** - Feature flag system
3. **internal/logging/logging.go** - Structured logging infrastructure
4. **internal/telemetry/telemetry.go** - Anonymous usage telemetry
5. **internal/scanner/plugin.go** - Pluggable pattern sources
6. **internal/scanner/engine.go** - Refactored scanning engine
7. **internal/profiler/profiler.go** - Performance profiling hooks
8. **cmd/azath/main.go** - Updated main with new systems

## Design Principles

- Backward compatible - no CLI changes
- Interface-driven for testability
- Zero external dependencies added
- Thread-safe by default
- Opt-in telemetry only
