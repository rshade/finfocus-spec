# Data model

One validated trace ID belongs to each RPC. A lifecycle contains up to 16 ordered windows.
Match by phase and occurrence. Keep plugin fields, fill absent dates and append source-only
windows without prices. Ambiguity skips a phase. Invalid ordering rolls back the whole merge.
