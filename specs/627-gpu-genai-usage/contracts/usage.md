# Usage and allocation contract

Workloads may report gpu_request, gpu_usage, tokens_input, tokens_output and tokens_cached.
Nodes may report gpu_allocatable. Read gen_ai.request.model, gen_ai.system and gpu_type as
strings and gpu_count as a finite non-negative number. Omit unknown values.
Compare component sums to total_cost using max(1e-9, 1e-6 × |total_cost|).
