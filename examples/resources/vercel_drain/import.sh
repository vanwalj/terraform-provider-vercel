#!/bin/bash

# Drains can be imported by their ID (with an optional team ID if the resource should be owned by a team)
terraform import vercel_drain.example "drain_id"

# or with team ID
terraform import vercel_drain.example "team_id/drain_id"