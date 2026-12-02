---
title: Roles versus permissions
weight: 1
---

Roles group permissions. Permissions describe actions. Give roles to users and check permissions throughout the application rather than scattering checks for `admin` or `writer` in handlers.

This lets you change which roles may edit articles without changing each endpoint. Direct permissions remain useful for exceptional grants, but are harder to review when used as the main assignment mechanism.
