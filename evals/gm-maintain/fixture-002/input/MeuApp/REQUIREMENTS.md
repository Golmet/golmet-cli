# REQUIREMENTS - MeuApp (synthetic)

> Minimal workspace seeded as an eval fixture of the `gm-maintain` skill.
> No real product data. Provides context for `gm_status`, `gm_next` and
> `gm_validate` during the maintenance routine.

## 1. Overview

Synthetic order-management product used only to validate the kit
maintenance cycle (F0 diagnose -> F1 plan -> F2 execution with per-step
confirm -> F3 re-verification).

## 2. Business Rules

### RN-001 - Order lookup

The system must allow looking up orders by number and by customer, with
pagination.

### RN-002 - Status tracking

The system must record each order status change with date, time and the
author of the operation.

## 3. Actors

- **Operator:** looks up orders and records status changes.
