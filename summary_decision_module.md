# Decision-Module Deep Summary (reco variant)

Scope: This summary covers [reco/decision-module](reco/decision-module) only.

## 1) System Role

The decision-module is a UDP client of car-integration that converts live vehicle telemetry into control commands (currently platooning-focused follower control).

Primary responsibilities:

1. Maintain connection and subscription to car-integration.
2. Cache latest vehicle state in Redis.
3. Compute decisions from currently active vehicles.
4. Emit decision_update datagrams back to car-integration.

Main implementation files:

- [reco/decision-module/main.go](reco/decision-module/main.go)
- [reco/decision-module/services/communication/connection.go](reco/decision-module/services/communication/connection.go)
- [reco/decision-module/services/communication/connection_manager.go](reco/decision-module/services/communication/connection_manager.go)
- [reco/decision-module/services/communication/pid-controller.go](reco/decision-module/services/communication/pid-controller.go)
- [reco/decision-module/services/decisions/decisions-manager.go](reco/decision-module/services/decisions/decisions-manager.go)
- [reco/decision-module/services/redis/CarCache.go](reco/decision-module/services/redis/CarCache.go)

## 2) Runtime Lifecycle

Startup sequence:

1. `services.Register()` initializes Redis then Sentry logger.
2. Resolves `car-integration` DNS host and connects UDP to port `6060`.
3. Starts connection reader goroutine (`Establish`).
4. Starts background keepalive loop.
5. Starts background subscribe maintenance loop (`live-updates`).
6. Starts decision subscription loop (`decision.Start`), which consumes OnDecisionUpdate and sends decision datagrams.

Key note: this process is single-binary, goroutine-based, and stateful in-memory plus Redis-backed cache.

## 3) Protocol and Channels

### Incoming datagrams handled

- `acknowledge`
- `update_vehicle_position` (main telemetry ingress)
- `update_vehicle_decision` (implemented branch currently unmarshals as UpdateVehiclesDatagram)

### Outgoing datagrams sent

- `connect`
- `keepalive`
- `subscribe` with content `live-updates`
- `decision_update`

### Internal channels

- `OnUpdateVehicles` (currently not driving core decision loop)
- `OnUpdateVehicle` (declared but not used in decision path)
- `OnDecisionUpdate` (primary queue for computed decisions)

## 4) End-to-End Decision Flow

```mermaid
sequenceDiagram
    participant CI as car-integration
    participant DM as decision-module
    participant R as Redis

    DM->>CI: connect + keepalive + subscribe(live-updates)
    CI-->>DM: update_vehicle_position
    DM->>R: SetLatestVehicleData(vin, vehicle)
    DM->>R: GetAllActiveVehicleVINs()
    DM->>R: GetLatestVehicleData(vin1, vin2)
    DM->>DM: CreateDecision(elapsed)
    DM-->>DM: enqueue OnDecisionUpdate
    DM->>CI: decision_update(vin, message)
```

## 5) Decision Logic Behavior

Core logic is in [reco/decision-module/services/communication/pid-controller.go](reco/decision-module/services/communication/pid-controller.go).

Behavior summary:

- Uses Redis active VINs as source of truth.
- Requires exactly 2 active vehicles; otherwise skips decisions.
- Chooses target/follower via `IsControlledByUser` flag.
- Uses front lidar/ultrasonic minimum as distance proxy.
- Uses PID controller to adjust follower speed relative to target speed.
- Sends control message formatted as `<SPEED,ANGLE>` with fixed angle `90`.
- Rate limits per VIN to 10Hz.

Safety logic:

- hard stop when current distance <= 100 cm (`slowDownDistance`),
- target inter-vehicle distance 30 cm,
- speed clamped to [0, 10].

## 6) Redis Cache Model

Redis is used as a short-term vehicle state cache:

- key `vehicle:{VIN}` stores latest serialized vehicle struct.
- key `vehicle_last_update:{VIN}` stores last timestamp.
- TTL is 30 minutes.
- active vehicles are filtered to updates newer than 5 seconds.

This creates a temporal “active set” abstraction independent of direct in-memory connection state.

## 7) Architecture Strengths

- Simple and understandable event pipeline from telemetry to decision.
- Redis-backed active-vehicle view makes decision logic resilient to message timing jitter.
- Explicit rate limiting on output decisions avoids command flooding.
- Pluggable decision architecture potential (separate decisions package and communication package).

## 8) Key Findings and Risks

### P0 (correctness / protocol reliability)

1. Ack retry loop is effectively single-attempt
- In [reco/decision-module/services/communication/connection.go](reco/decision-module/services/communication/connection.go), `WriteAcknowledgedDatagram` returns from first loop iteration, so retries are not actually used.

2. Subscription health check likely mismatched
- `MaintainSubscription` is called with `live-updates`, but its health-check switch only handles `vehicles` and reads `LastOnUpdateVehiclesDatagram` in [reco/decision-module/services/communication/connection_manager.go](reco/decision-module/services/communication/connection_manager.go).
- This can make subscription liveness checks ineffective.

3. Datagram type handling inconsistency
- `ProcessDatagram` case `update_vehicle_decision` unmarshals to `UpdateVehiclesDatagram` in [reco/decision-module/services/communication/connection.go](reco/decision-module/services/communication/connection.go), which appears semantically mismatched.

### P1 (logic quality / behavioral constraints)

1. Decision logic hard-locked to exactly two active vehicles
- Any other fleet size disables decision generation.

2. Reliance on `IsControlledByUser` for role assignment
- If both or neither vehicle is user-controlled, decisions are skipped.

3. Fixed steering angle
- Output always uses angle 90 despite included Stanley controller helpers.
- Stanley functions are currently unused in command generation path.

4. Redis active list uses KEYS
- [reco/decision-module/services/redis/CarCache.go](reco/decision-module/services/redis/CarCache.go) uses `KEYS`, which is potentially expensive at scale.

### P2 (maintainability / operations)

1. Hardcoded Sentry DSN in source
- [reco/decision-module/services/logger/logger.go](reco/decision-module/services/logger/logger.go).

2. Mixed concern in communication package
- Protocol handling, persistence triggers, and control policy coupling are relatively tight.

3. No explicit health/readiness endpoint
- Redis health is checked at init, but runtime health is not exposed.

## 9) Current Compile/Lint Findings in Workspace

From editor diagnostics:

- [reco/decision-module/services/communication/connection.go](reco/decision-module/services/communication/connection.go):
  - ineffective break statement in reader goroutine select block.
  - loop in `WriteAcknowledgedDatagram` is unconditionally terminated (aligns with retry finding).
- [reco/decision-module/services/communication/connection_manager.go](reco/decision-module/services/communication/connection_manager.go):
  - suggests `time.Since(lastUpdateTime)` style over `time.Now().Sub(lastUpdateTime)`.

## 10) Suggested Hardening Plan

1. Fix acknowledged-send retry loop and validate with packet loss simulation.
2. Align subscription liveness checks with `live-updates` + `update_vehicle_position` path.
3. Correct datagram type parsing for `update_vehicle_decision` case.
4. Decouple role assignment from a single boolean and support N-vehicle strategy.
5. Move DSN/config to environment variables and add runtime health endpoint.
6. Replace Redis `KEYS` with `SCAN` for scalability.

## 11) Environment Assumptions

- car-integration hostname resolvable as `car-integration`.
- UDP destination port fixed at `6060`.
- Redis reachable (defaults `redis:6379`, DB default `1`).
- Decision loop behavior expects timely updates (<5s) for active-vehicle membership.
