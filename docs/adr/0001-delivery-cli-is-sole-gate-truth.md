# Delivery CLI is the sole Delivery Gate truth

Agents and humans may use Skills, the `/ai-coding` workbench, or Scratch Work to move an **RD** forward, but only the **Delivery CLI** (`scripts/delivery_workflow`) decides whether each **Delivery Gate** passed. Static page summaries and agent self-report do not count as **All Passed**. We chose this over "UI green" or dual truth sources so fake throughput cannot skip real tests or readiness checks.
