---------------------------- MODULE GatewayRetry ----------------------------
(***************************************************************************)
(* Formal model of Section 1 of the LLM Gateway Failure Semantics spec     *)
(* (docs/spec.md): what a gateway may do when an upstream stream fails.    *)
(*                                                                         *)
(* One request asks for N tokens. The gateway relays tokens from an        *)
(* upstream attempt to the client; any attempt can fail at any point.      *)
(* POLICY is the gateway's behavior after a failure:                       *)
(*   "commit" - retry only before the commit point (first token sent to    *)
(*              the client); after it, end the stream with an error.       *)
(*   "resume" - retry at any time; the new attempt continues from the      *)
(*              first position the client has not received.                *)
(*   "naive"  - retry at any time from the beginning, forwarding           *)
(*              everything (the bug in our naive-retry reference gateway). *)
(*   "silent" - like "commit", but report success after a failure past     *)
(*              the commit point instead of an error.                      *)
(* TLC should find no violation for "commit" and "resume", and a           *)
(* counterexample trace for "naive" (duplicates) and "silent" (loss).      *)
(***************************************************************************)
EXTENDS Naturals, Sequences

CONSTANTS N, MaxAttempts, POLICY

ASSUME N \in Nat \ {0} /\ MaxAttempts \in Nat \ {0}
ASSUME POLICY \in {"commit", "resume", "naive", "silent"}

VARIABLES
    delivered,  \* token positions the client has received, in order
    upPos,      \* next position the current upstream attempt will send
    attempt,    \* current upstream attempt (1-based)
    up,         \* state of the current attempt: "streaming", "failed", "done"
    outcome     \* what the client is told: "pending", "success", "error"

vars == <<delivered, upPos, attempt, up, outcome>>

TypeOK ==
    /\ delivered \in Seq(0..N)
    /\ upPos \in 0..N
    /\ attempt \in 1..MaxAttempts
    /\ up \in {"streaming", "failed", "done"}
    /\ outcome \in {"pending", "success", "error"}

\* The commit point: the client has received at least one token.
Committed == Len(delivered) > 0

Init ==
    /\ delivered = <<>>
    /\ upPos = 0
    /\ attempt = 1
    /\ up = "streaming"
    /\ outcome = "pending"

\* The upstream sends its next token and the gateway forwards it.
Forward ==
    /\ outcome = "pending" /\ up = "streaming" /\ upPos < N
    /\ delivered' = Append(delivered, upPos)
    /\ upPos' = upPos + 1
    /\ UNCHANGED <<attempt, up, outcome>>

\* The upstream completes and the gateway ends the stream successfully.
Finish ==
    /\ outcome = "pending" /\ up = "streaming" /\ upPos = N
    /\ up' = "done"
    /\ outcome' = "success"
    /\ UNCHANGED <<delivered, upPos, attempt>>

\* The upstream attempt fails at any point (close, reset, error, stall).
Fail ==
    /\ outcome = "pending" /\ up = "streaming"
    /\ up' = "failed"
    /\ UNCHANGED <<delivered, upPos, attempt, outcome>>

MayRetry ==
    CASE POLICY \in {"commit", "silent"} -> ~Committed
      [] OTHER                           -> TRUE

RestartAt ==
    CASE POLICY = "resume" -> Len(delivered)
      [] OTHER             -> 0

\* The gateway starts a new upstream attempt.
Retry ==
    /\ outcome = "pending" /\ up = "failed"
    /\ attempt < MaxAttempts /\ MayRetry
    /\ attempt' = attempt + 1
    /\ upPos' = RestartAt
    /\ up' = "streaming"
    /\ UNCHANGED <<delivered, outcome>>

\* The gateway stops retrying and ends the stream.
GiveUp ==
    /\ outcome = "pending" /\ up = "failed"
    /\ attempt = MaxAttempts \/ ~MayRetry
    /\ outcome' = IF POLICY = "silent" /\ Committed THEN "success" ELSE "error"
    /\ UNCHANGED <<delivered, upPos, attempt, up>>

\* Finished requests stay finished.
Done ==
    /\ outcome # "pending"
    /\ UNCHANGED vars

Next == Forward \/ Finish \/ Fail \/ Retry \/ GiveUp \/ Done

Spec == Init /\ [][Next]_vars /\ WF_vars(Forward \/ Finish \/ Retry \/ GiveUp)

-----------------------------------------------------------------------------
(* Section 1 requirements, stated over what the client observes.           *)

\* §1.2 / §1.3: positions arrive in order, with no duplicates and no gaps.
NoDuplicateOrGap == \A i \in 1..Len(delivered) : delivered[i] = i - 1

\* §1.4: a stream reported as successful contains every position.
NoSilentLoss == outcome = "success" => Len(delivered) = N

\* Every request eventually ends, successfully or with a visible error.
Terminates == <>(outcome # "pending")
=============================================================================
