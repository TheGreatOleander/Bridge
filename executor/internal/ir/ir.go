
package ir

import "time"

type ActionIR struct {
    ID        string
    Effect    EffectType
    Target    string
    Params    map[string]string

    IssuedAt  time.Time
    ExpiresAt time.Time

    Capability CapabilityToken
    Reversal   *ReversalPlan
}

type EffectType string

const (
    KillProcess EffectType = "kill_process"
    BlockIP     EffectType = "block_ip"
    Quarantine  EffectType = "quarantine_file"
)

type CapabilityToken struct {
    Allows     []EffectType
    Scope      string
    Issuer     string
    Nonce      string
    Signature  string
}

type ReversalPlan struct {
    UndoEffect EffectType
    Target     string
    Deadline   time.Time
}
