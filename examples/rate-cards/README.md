# Rate Card Examples

A rate card is a price list that you write, for plugins that can't get your prices any other way. See the
[rate card guide](../../docs/rate-card.md) for every field and rule.

| File | Shows |
| --- | --- |
| [gpu-cloud.yaml](gpu-cloud.yaml) | A contract that ends, a price per region, a price that changes on a date, storage and IPs |
| [self-hosted-vm.yaml](self-hosted-vm.yaml) | Internal rates for your own hosts, with service tiers |

Every SKU, region and rate is made up. Each rate is `1.00` so that nobody mistakes it for a real price.

The tests load both files and check them against
[rate_card.schema.json](../../schemas/rate_card.schema.json):

```bash
go test -run TestExampleCards ./sdk/go/ratecard/
```
