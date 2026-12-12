# TodoList

TodoList is an application for creating todo lists. The IAM service authenticates and authorizes users and issues **Access Tokens** for relying services to verify.

## Language

**Access Token**:
A short-lived JWT issued by **IAM** that identifies a user and is verified by relying services such as the todo service.
_Avoid_: Session token, user verification token

**Signing Key**:
The private key (and its paired public key) that **IAM** uses to sign **Access Tokens**. Exactly one key is active for signing at a time.
_Avoid_: Active secret, JWT secret

**Verification Key**:
The public half of a **Signing Key**, published in the **JWKS** so relying services can verify **Access Token** signatures.
_Avoid_: Public secret, user verification key

**JWKS**:
The JSON Web Key Set served at `/.well-known/jwks.json`, containing all loaded **Verification Keys** (active and retired).
_Avoid_: Key endpoint, public key list

**Key Rotation**:
Switching the **Signing Key** used for new **Access Tokens** while keeping retired **Verification Keys** in the **JWKS** until existing tokens expire.
_Avoid_: Key rollover
