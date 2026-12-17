# REQUIREMENTS - Eval Product (synthetic)

> Minimal workspace seeded as an eval fixture. No real product data.
> Provides product-scoped context for `gm_next` and `gm_status`.

## 1. Overview

Synthetic order-management product used only to validate the kit
diagnosis (read-only F0).

## 2. Business Rules

### RN-001 - Order lookup

The system must allow looking up orders by number and by customer, with
pagination.

## 3. Actors

- **Operator:** looks up orders.
