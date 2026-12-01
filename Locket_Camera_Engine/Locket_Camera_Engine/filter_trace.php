<?php
/** Local diagnostics disabled in production for 0% CPU overhead. */
function filter_trace_event(string $event, array $details = []): void {}
function filter_trace_summary(array $body): array { return []; }

