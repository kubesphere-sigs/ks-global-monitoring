## v2.3.0

### Enhancements

- Change image registry to hub.kubsphere.com.cn.
- Adaptor Unified Foundation Layer.


## v2.2.2

### Enhancements

- Add the `eventsAlerting` OpenSearch configuration to the default values and README examples.
- Update the `wiz-telemetry-console` image reference.


## v2.2.1

### Features

- Add events rule group APIS.
- Add authentication to the alert APIs.

### Enhancements

- Update version to 2.2.1 and set specific image tag.


## v2.1.0

### Features

- Support regular tenants in accessing and using network observability.

### Enhancements

- Update the monitoring query PromQL expression.
- Add V2 APIs for auditing, events, logs, and notification history.
- Add APIs for alerting.


## v2.0.0

### Features

- Support eBPF-based network observability including network topology, service topology (HTTP), and traffic logs (HTTP). (Provided in collaboration with the WizTelemetry Network Observability extension)
- Tracing support Apdex.

### Enhancements

- Updated the monitoring query PromQL expression.

### Bug Fixes

- Fix bug panic when there is no span index.
- Fix bug that logs cannot be sorted when exported.
- Fix the persistent volume usage issue in the workspace overview.
- Fixed the problem that the monitoring API cannot limit the query to a specific cluster when querying across clusters.
- Fixed the monitoring API unauthorized access.
- Fixed the problem that the monitoring API does not support container indicator sorting.


## v1.3.0

### Features

- Add tracing API.

### Enhancements

- Allow setting QoS and Burst of KubeSphere Client.

### Bug Fixes

- Fix the monitoring API unauthorized access vulnerability.


## v1.2.2

### Features

- Support customizing the index format of OpenSearch when using it as the backend storage.

### Enhancements

- Support nanosecond-level sorting queries when using OpenSearch as the backend storage.


## v1.0.0

The `WhizardTelemetry Platform Service` is a new service created by extracting observable-related functionalities from the original `KubeSphere APIServer` that serves as the shared `APIServer` for various observable services in the `WhizardTelemetry Observability Platform`, acting as a common backend platform service for all observable functionalities. Currently, it provides APIs for monitoring, logging, auditing, events, notifications, and other services.

### Deprecations

- The monitoring API `monitoring.kubesphere.io/v1alpha3` was deprecated in KSE 3.5 and officially removed in KSE v4.1.0.
- The logging, auditing and events API `tenant.kubesphere.io/v1alpha2` was officially removed in KSE v4.1.0.

### API Changes

- The monitoring API has been upgraded to version `monitoring.kubesphere.io/v1beta1`. For more API details, refer to [WhizardTelemetry Monitoring Developer Documentation](https://github.com/kubesphere-extensions/kse-extensions/blob/v4.1.0/whizard-telemetry/montoring-extension-dev-guide.md#whizardtelemetry-monitoring-api-%E5%8F%82%E8%80%83) and [Swagger](https://github.com/kubesphere-extensions/kse-extensions/blob/v4.1.0/whizard-telemetry/swagger.json).
- The logging, auditing, events, and notification history APIs have been upgraded to version `logging.kubesphere.io/v1beta2`. For more API details, please refer to the [WhizardTelemetry Logging Developer Documentation](https://github.com/kubesphere-extensions/kse-extensions/blob/v4.1.0/whizard-telemetry/logging-dev-guide.md#whizardtelemetry-api-%E5%8F%82%E8%80%83) and [Swagger](https://github.com/kubesphere-extensions/kse-extensions/blob/v4.1.0/whizard-telemetry/swagger.json).

### Features

- Integrated KubeSphere authentication, supporting user permission validation.
- Monitoring API supports loading PromQL query expressions via template files.
- Monitoring API supports custom component queries.

### Enhancements

- Optimized the query performance of the monitoring API.
- Optimized the query performance of the logging API.
- Optimized the query performance of the auditing API.
- Optimized the query performance of the events API.
- Optimized the query performance of the notification history API.
