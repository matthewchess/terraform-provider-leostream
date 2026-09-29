# Copyright (c) HashiCorp, Inc.

resource "leostream_policy" "cobre_prod" {
  name  = "cobre-prod-policy"
  notes = "Production cobre cohort. Pools are attached with leostream_pool_assignment."
}

# A policy is only a container; the pools it offers are separate resources.
resource "leostream_pool_assignment" "cobre_prod_windows" {
  policy_id = leostream_policy.cobre_prod.id
  pool_id   = 9
}

output "leostream_policy" {
  value = leostream_policy.cobre_prod
}
