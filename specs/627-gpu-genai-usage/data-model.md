# Data model

UsageRow retains subject, metric, amount and unit. GPU rates integrate to gpu-hours.
Token rates and window counts both use tokens, distinguished by StatsMode.
AllocationRow.cost_components maps names to costs in the row currency. A populated map is
complete. CPU and memory mirrors do not add to it. Descriptor attributes stay a Struct.
