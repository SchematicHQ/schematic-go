# Reference
## accounts
<details><summary><code>client.Accounts.ListAccountMembers() -> *schematichq.ListAccountMembersResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListAccountMembersRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    Role: schematichq.AccountMemberRoleAdmin.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Accounts.ListAccountMembers(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search filter
    
</dd>
</dl>

<dl>
<dd>

**role:** `*schematichq.AccountMemberRole` — Filter by member role
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.GetAccountMember(AccountMemberID) -> *schematichq.GetAccountMemberResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Accounts.GetAccountMember(
    context.TODO(),
    "account_member_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountMemberID:** `string` — account_member_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.CountAccountMembers() -> *schematichq.CountAccountMembersResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountAccountMembersRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    Role: schematichq.AccountMemberRoleAdmin.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Accounts.CountAccountMembers(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search filter
    
</dd>
</dl>

<dl>
<dd>

**role:** `*schematichq.AccountMemberRole` — Filter by member role
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.ListAPIKeys() -> *schematichq.ListAPIKeysResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListAPIKeysRequest{
    EnvironmentID: schematichq.String(
        "environment_id",
    ),
    RequireEnvironment: true,
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Accounts.ListAPIKeys(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**environmentID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**requireEnvironment:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.GetAPIKey(APIKeyID) -> *schematichq.GetAPIKeyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Accounts.GetAPIKey(
    context.TODO(),
    "api_key_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**apiKeyID:** `string` — api_key_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.CountAPIKeys() -> *schematichq.CountAPIKeysResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountAPIKeysRequest{
    EnvironmentID: schematichq.String(
        "environment_id",
    ),
    RequireEnvironment: true,
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Accounts.CountAPIKeys(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**environmentID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**requireEnvironment:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.ListAuditLogs() -> *schematichq.ListAuditLogsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListAuditLogsRequest{
    ActorType: schematichq.ActorTypeAPIKey.Ptr(),
    CompanyID: schematichq.String(
        "company_id",
    ),
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    EndUserID: schematichq.String(
        "end_user_id",
    ),
    EnvironmentID: schematichq.String(
        "environment_id",
    ),
    Q: schematichq.String(
        "q",
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Accounts.ListAuditLogs(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**actorType:** `*schematichq.ActorType` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**endUserID:** `*string` — Only entries made with a temporary access token issued for this user
    
</dd>
</dl>

<dl>
<dd>

**environmentID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.GetAuditLog(AuditLogID) -> *schematichq.GetAuditLogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Accounts.GetAuditLog(
    context.TODO(),
    "audit_log_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**auditLogID:** `string` — audit_log_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.CountAuditLogs() -> *schematichq.CountAuditLogsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountAuditLogsRequest{
    ActorType: schematichq.ActorTypeAPIKey.Ptr(),
    CompanyID: schematichq.String(
        "company_id",
    ),
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    EndUserID: schematichq.String(
        "end_user_id",
    ),
    EnvironmentID: schematichq.String(
        "environment_id",
    ),
    Q: schematichq.String(
        "q",
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Accounts.CountAuditLogs(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**actorType:** `*schematichq.ActorType` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**endUserID:** `*string` — Only entries made with a temporary access token issued for this user
    
</dd>
</dl>

<dl>
<dd>

**environmentID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.ListEnvironments() -> *schematichq.ListEnvironmentsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListEnvironmentsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Accounts.ListEnvironments(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.GetEnvironment(EnvironmentID) -> *schematichq.GetEnvironmentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Accounts.GetEnvironment(
    context.TODO(),
    "environment_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**environmentID:** `string` — environment_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.GetOnboardingState() -> *schematichq.GetOnboardingStateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Accounts.GetOnboardingState(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.UpdateOnboardingState(request) -> *schematichq.UpdateOnboardingStateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateOnboardingStateRequestBody{}
_, err := client.Accounts.UpdateOnboardingState(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**country:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**dismissed:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**path:** `*schematichq.OnboardingPath` 
    
</dd>
</dl>

<dl>
<dd>

**pricingPageURL:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**track:** `*schematichq.OnboardingTrack` 
    
</dd>
</dl>

<dl>
<dd>

**websiteURL:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.Quickstart() -> *schematichq.QuickstartResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Accounts.Quickstart(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Accounts.GetWhoAmI() -> *schematichq.GetWhoAmIResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Accounts.GetWhoAmI(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## billing
<details><summary><code>client.Billing.ListCoupons() -> *schematichq.ListCouponsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCouponsRequest{
    IsActive: schematichq.Bool(
        true,
    ),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListCoupons(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**isActive:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpsertBillingCoupon(request) -> *schematichq.UpsertBillingCouponResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateCouponRequestBody{
    AmountOff: int64(1000000),
    Duration: "duration",
    DurationInMonths: int64(1000000),
    ExternalID: "external_id",
    MaxRedemptions: int64(1000000),
    Name: "name",
    PercentOff: 1.1,
    TimesRedeemed: int64(1000000),
}
_, err := client.Billing.UpsertBillingCoupon(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**amountOff:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**duration:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**durationInMonths:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**maxRedemptions:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**percentOff:** `float64` 
    
</dd>
</dl>

<dl>
<dd>

**timesRedeemed:** `int64` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DeleteBillingCoupon(BillingID) -> *schematichq.DeleteBillingCouponResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DeleteBillingCoupon(
    context.TODO(),
    "billing_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingID:** `string` — billing_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DeleteBillingCustomer(BillingID) -> *schematichq.DeleteBillingCustomerResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DeleteBillingCustomer(
    context.TODO(),
    "billing_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingID:** `string` — billing_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpsertBillingCustomer(request) -> *schematichq.UpsertBillingCustomerResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingCustomerRequestBody{
    Email: "email",
    ExternalID: "external_id",
    Meta: map[string]string{
        "key": "value",
    },
    Name: "name",
}
_, err := client.Billing.UpsertBillingCustomer(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**defaultPaymentMethodID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**meta:** `map[string]string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListCustomersWithSubscriptions() -> *schematichq.ListCustomersWithSubscriptionsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCustomersWithSubscriptionsRequest{
    CompanyIDs: []*string{
        schematichq.String(
            "company_ids",
        ),
    },
    Name: schematichq.String(
        "name",
    ),
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListCustomersWithSubscriptions(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.CountCustomers() -> *schematichq.CountCustomersResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCustomersRequest{
    CompanyIDs: []*string{
        schematichq.String(
            "company_ids",
        ),
    },
    Name: schematichq.String(
        "name",
    ),
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.CountCustomers(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListDiscounts() -> *schematichq.ListDiscountsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListDiscountsRequest{
    Archived: schematichq.Bool(
        true,
    ),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListDiscounts(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**archived:** `*bool` — Only archived discounts, or only those still offered. Leave empty for both.
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by name.
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.CreateDiscount(request) -> *schematichq.CreateDiscountResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertDiscountRequestBody{
    AppliesTo: schematichq.DiscountTargetBase,
    Duration: schematichq.DiscountDurationForever,
    Kind: schematichq.DiscountKindFixed,
    Name: "name",
}
_, err := client.Billing.CreateDiscount(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.UpsertDiscountRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.GetDiscount(DiscountID) -> *schematichq.GetDiscountResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.GetDiscount(
    context.TODO(),
    "discount_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**discountID:** `string` — discount_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpdateDiscount(DiscountID, request) -> *schematichq.UpdateDiscountResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertDiscountRequestBody{
    AppliesTo: schematichq.DiscountTargetBase,
    Duration: schematichq.DiscountDurationForever,
    Kind: schematichq.DiscountKindFixed,
    Name: "name",
}
_, err := client.Billing.UpdateDiscount(
    context.TODO(),
    "discount_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**discountID:** `string` — discount_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.UpsertDiscountRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ArchiveDiscount(DiscountID) -> *schematichq.ArchiveDiscountResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.ArchiveDiscount(
    context.TODO(),
    "discount_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**discountID:** `string` — discount_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.GetDiscountUsage(DiscountID) -> *schematichq.GetDiscountUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.GetDiscountUsage(
    context.TODO(),
    "discount_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**discountID:** `string` — discount_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.CountDiscounts() -> *schematichq.CountDiscountsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountDiscountsRequest{
    Archived: schematichq.Bool(
        true,
    ),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.CountDiscounts(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**archived:** `*bool` — Only archived discounts, or only those still offered. Leave empty for both.
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by name.
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListInvoices() -> *schematichq.ListInvoicesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListInvoicesRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    CustomerExternalID: "customer_external_id",
    SubscriptionExternalID: "subscription_external_id",
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListInvoices(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customerExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**subscriptionExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpsertInvoice(request) -> *schematichq.UpsertInvoiceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateInvoiceRequestBody{
    AmountDue: int64(1000000),
    AmountPaid: int64(1000000),
    AmountRemaining: int64(1000000),
    CollectionMethod: "collection_method",
    Currency: schematichq.CurrencyAed,
    CustomerExternalID: "customer_external_id",
    Subtotal: int64(1000000),
}
_, err := client.Billing.UpsertInvoice(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**amountDue:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**amountPaid:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**amountRemaining:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**collectionMethod:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**customerExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**dueDate:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**endingBalance:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodExternalID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**startingBalance:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.InvoiceStatus` 
    
</dd>
</dl>

<dl>
<dd>

**subscriptionExternalID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**subtotal:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**total:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**url:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DeleteBillingInvoice(BillingID) -> *schematichq.DeleteBillingInvoiceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DeleteBillingInvoice(
    context.TODO(),
    "billing_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingID:** `string` — billing_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListMeters() -> *schematichq.ListMetersResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListMetersRequest{
    DisplayName: schematichq.String(
        "display_name",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListMeters(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**displayName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpsertBillingMeter(request) -> *schematichq.UpsertBillingMeterResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateMeterRequestBody{
    DisplayName: "display_name",
    EventName: "event_name",
    EventPayloadKey: "event_payload_key",
    ExternalID: "external_id",
}
_, err := client.Billing.UpsertBillingMeter(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**displayName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**eventName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**eventPayloadKey:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListPaymentMethods() -> *schematichq.ListPaymentMethodsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListPaymentMethodsRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    CustomerExternalID: "customer_external_id",
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListPaymentMethods(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customerExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpsertPaymentMethod(request) -> *schematichq.UpsertPaymentMethodResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreatePaymentMethodRequestBody{
    CustomerExternalID: "customer_external_id",
    ExternalID: "external_id",
    PaymentMethodType: "payment_method_type",
}
_, err := client.Billing.UpsertPaymentMethod(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**accountLast4:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**accountName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**bankName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**billingEmail:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**billingName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**cardBrand:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**cardExpMonth:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**cardExpYear:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**cardLast4:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customerBillingDetails:** `*schematichq.PaymentMethodBillingDetailsRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**customerExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**externalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodType:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DeletePaymentMethodByExternalID(BillingID) -> *schematichq.DeletePaymentMethodByExternalIDResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DeletePaymentMethodByExternalID(
    context.TODO(),
    "billing_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingID:** `string` — billing_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListBillingPrices() -> *schematichq.ListBillingPricesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListBillingPricesRequest{
    Currency: schematichq.CurrencyAed.Ptr(),
    ForInitialPlan: schematichq.Bool(
        true,
    ),
    ForTrialExpiryPlan: schematichq.Bool(
        true,
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Interval: schematichq.String(
        "interval",
    ),
    IntervalCount: schematichq.Int64(
        int64(1000000),
    ),
    IsActive: schematichq.Bool(
        true,
    ),
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    Price: schematichq.Int64(
        int64(1000000),
    ),
    ProductID: schematichq.String(
        "product_id",
    ),
    ProductIDs: []*string{
        schematichq.String(
            "product_ids",
        ),
    },
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    TiersMode: schematichq.BillingTiersModeGraduated.Ptr(),
    UsageType: schematichq.BillingPriceUsageTypeLicensed.Ptr(),
    WithMeter: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListBillingPrices(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**currency:** `*schematichq.Currency` — Filter for prices in a specific currency (e.g. usd, eur)
    
</dd>
</dl>

<dl>
<dd>

**forInitialPlan:** `*bool` — Filter for prices valid for initial plans (free prices only)
    
</dd>
</dl>

<dl>
<dd>

**forTrialExpiryPlan:** `*bool` — Filter for prices valid for trial expiry plans (free prices only)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**interval:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**intervalCount:** `*int64` — Filter for prices billed every N intervals; combine with interval (e.g. interval=month, interval_count=3 for quarterly)
    
</dd>
</dl>

<dl>
<dd>

**isActive:** `*bool` — Filter for active prices on active products (defaults to true if not specified)
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter for prices belonging to a specific plan version (e.g. the latest published version)
    
</dd>
</dl>

<dl>
<dd>

**price:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**tiersMode:** `*schematichq.BillingTiersMode` 
    
</dd>
</dl>

<dl>
<dd>

**usageType:** `*schematichq.BillingPriceUsageType` 
    
</dd>
</dl>

<dl>
<dd>

**withMeter:** `*bool` — Filter for prices with a meter
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpsertBillingPrice(request) -> *schematichq.UpsertBillingPriceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingPriceRequestBody{
    BillingScheme: schematichq.BillingPriceSchemePerUnit,
    Currency: schematichq.CurrencyAed,
    ExternalAccountID: "external_account_id",
    Interval: "interval",
    IsActive: true,
    Price: int64(1000000),
    PriceExternalID: "price_external_id",
    PriceTiers: []*schematichq.CreateBillingPriceTierRequestBody{
        &schematichq.CreateBillingPriceTierRequestBody{
            PriceExternalID: "price_external_id",
        },
    },
    ProductExternalID: "product_external_id",
    UsageType: schematichq.BillingPriceUsageTypeLicensed,
}
_, err := client.Billing.UpsertBillingPrice(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingScheme:** `schematichq.BillingPriceScheme` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**externalAccountID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**interval:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**intervalCount:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**isActive:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**meterID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**nickname:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**packageSize:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**price:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**priceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**priceExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**priceTiers:** `[]*schematichq.CreateBillingPriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**productExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**tiersMode:** `*schematichq.BillingTiersMode` 
    
</dd>
</dl>

<dl>
<dd>

**usageType:** `schematichq.BillingPriceUsageType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DeleteBillingProduct(BillingID) -> *schematichq.DeleteBillingProductResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DeleteBillingProduct(
    context.TODO(),
    "billing_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingID:** `string` — billing_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListBillingProductPrices() -> *schematichq.ListBillingProductPricesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListBillingProductPricesRequest{
    Currency: schematichq.CurrencyAed.Ptr(),
    ForInitialPlan: schematichq.Bool(
        true,
    ),
    ForTrialExpiryPlan: schematichq.Bool(
        true,
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Interval: schematichq.String(
        "interval",
    ),
    IntervalCount: schematichq.Int64(
        int64(1000000),
    ),
    IsActive: schematichq.Bool(
        true,
    ),
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    Price: schematichq.Int64(
        int64(1000000),
    ),
    ProductID: schematichq.String(
        "product_id",
    ),
    ProductIDs: []*string{
        schematichq.String(
            "product_ids",
        ),
    },
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    TiersMode: schematichq.BillingTiersModeGraduated.Ptr(),
    UsageType: schematichq.BillingPriceUsageTypeLicensed.Ptr(),
    WithMeter: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListBillingProductPrices(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**currency:** `*schematichq.Currency` — Filter for prices in a specific currency (e.g. usd, eur)
    
</dd>
</dl>

<dl>
<dd>

**forInitialPlan:** `*bool` — Filter for prices valid for initial plans (free prices only)
    
</dd>
</dl>

<dl>
<dd>

**forTrialExpiryPlan:** `*bool` — Filter for prices valid for trial expiry plans (free prices only)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**interval:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**intervalCount:** `*int64` — Filter for prices billed every N intervals; combine with interval (e.g. interval=month, interval_count=3 for quarterly)
    
</dd>
</dl>

<dl>
<dd>

**isActive:** `*bool` — Filter for active prices on active products (defaults to true if not specified)
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter for prices belonging to a specific plan version (e.g. the latest published version)
    
</dd>
</dl>

<dl>
<dd>

**price:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**productID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**productIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**tiersMode:** `*schematichq.BillingTiersMode` 
    
</dd>
</dl>

<dl>
<dd>

**usageType:** `*schematichq.BillingPriceUsageType` 
    
</dd>
</dl>

<dl>
<dd>

**withMeter:** `*bool` — Filter for prices with a meter
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DeleteProductPrice(BillingID) -> *schematichq.DeleteProductPriceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DeleteProductPrice(
    context.TODO(),
    "billing_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingID:** `string` — billing_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpsertBillingProduct(request) -> *schematichq.UpsertBillingProductResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingProductRequestBody{
    ExternalID: "external_id",
    Price: 1.1,
}
_, err := client.Billing.UpsertBillingProduct(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**externalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**isActive:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**price:** `float64` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListBillingProducts() -> *schematichq.ListBillingProductsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListBillingProductsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    IsActive: schematichq.Bool(
        true,
    ),
    Name: schematichq.String(
        "name",
    ),
    PriceUsageType: schematichq.BillingPriceUsageTypeLicensed.Ptr(),
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    RecurringChargesOnly: schematichq.Bool(
        true,
    ),
    WithOneTimeCharges: schematichq.Bool(
        true,
    ),
    WithPricesOnly: schematichq.Bool(
        true,
    ),
    WithZeroPrice: schematichq.Bool(
        true,
    ),
    WithoutLinkedToPlan: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListBillingProducts(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**isActive:** `*bool` — Filter products that are active. Defaults to true if not specified
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**priceUsageType:** `*schematichq.BillingPriceUsageType` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**recurringChargesOnly:** `*bool` — Filter to products that have at least one recurring price
    
</dd>
</dl>

<dl>
<dd>

**withOneTimeCharges:** `*bool` — Filter products that are one time charges
    
</dd>
</dl>

<dl>
<dd>

**withPricesOnly:** `*bool` — Filter products that have prices
    
</dd>
</dl>

<dl>
<dd>

**withZeroPrice:** `*bool` — Filter products that have zero price for free subscription type
    
</dd>
</dl>

<dl>
<dd>

**withoutLinkedToPlan:** `*bool` — Filter products that are not linked to any plan
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.CountBillingProducts() -> *schematichq.CountBillingProductsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountBillingProductsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    IsActive: schematichq.Bool(
        true,
    ),
    Name: schematichq.String(
        "name",
    ),
    PriceUsageType: schematichq.BillingPriceUsageTypeLicensed.Ptr(),
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    RecurringChargesOnly: schematichq.Bool(
        true,
    ),
    WithOneTimeCharges: schematichq.Bool(
        true,
    ),
    WithPricesOnly: schematichq.Bool(
        true,
    ),
    WithZeroPrice: schematichq.Bool(
        true,
    ),
    WithoutLinkedToPlan: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.CountBillingProducts(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**isActive:** `*bool` — Filter products that are active. Defaults to true if not specified
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**priceUsageType:** `*schematichq.BillingPriceUsageType` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**recurringChargesOnly:** `*bool` — Filter to products that have at least one recurring price
    
</dd>
</dl>

<dl>
<dd>

**withOneTimeCharges:** `*bool` — Filter products that are one time charges
    
</dd>
</dl>

<dl>
<dd>

**withPricesOnly:** `*bool` — Filter products that have prices
    
</dd>
</dl>

<dl>
<dd>

**withZeroPrice:** `*bool` — Filter products that have zero price for free subscription type
    
</dd>
</dl>

<dl>
<dd>

**withoutLinkedToPlan:** `*bool` — Filter products that are not linked to any plan
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListCompanyBillingProfiles() -> *schematichq.ListCompanyBillingProfilesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompanyBillingProfilesRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    IsDefault: schematichq.Bool(
        true,
    ),
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListCompanyBillingProfiles(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpdateCompanyBillingProfile(BillingProfileID, request) -> *schematichq.UpdateCompanyBillingProfileResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCompanyBillingProfileRequestBody{
    CollectionMethod: schematichq.BillingCollectionMethodChargeAutomatically,
}
_, err := client.Billing.UpdateCompanyBillingProfile(
    context.TODO(),
    "billing_profile_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProfileID:** `string` — billing_profile_id
    
</dd>
</dl>

<dl>
<dd>

**billingDetails:** `*schematichq.ContractBillingDetailsRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**collectionMethod:** `schematichq.BillingCollectionMethod` 
    
</dd>
</dl>

<dl>
<dd>

**collector:** `*schematichq.Collector` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**daysUntilDue:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**gatingDays:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**overdraftLimit:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**paymentGating:** `*schematichq.PaymentGating` 
    
</dd>
</dl>

<dl>
<dd>

**paymentMethodID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**prorationBehavior:** `*schematichq.ProrationBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**purchaseOrder:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.GetCompanyContract(BillingProfileID) -> *schematichq.GetCompanyContractResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.GetCompanyContract(
    context.TODO(),
    "billing_profile_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProfileID:** `string` — billing_profile_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DownloadContractDocument(BillingProfileID) -> string</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DownloadContractDocument(
    context.TODO(),
    "billing_profile_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProfileID:** `string` — billing_profile_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UploadContractDocument(BillingProfileID, request) -> *schematichq.UploadContractDocumentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UploadContractDocumentRequest{
    File: strings.NewReader(
        "",
    ),
}
_, err := client.Billing.UploadContractDocument(
    context.TODO(),
    "billing_profile_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProfileID:** `string` — billing_profile_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DeleteContractDocument(BillingProfileID) -> *schematichq.DeleteContractDocumentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DeleteContractDocument(
    context.TODO(),
    "billing_profile_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProfileID:** `string` — billing_profile_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.GetBillingSettings() -> *schematichq.GetBillingSettingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.GetBillingSettings(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpdateBillingSettings(request) -> *schematichq.UpdateBillingSettingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateBillingSettingsRequestBody{}
_, err := client.Billing.UpdateBillingSettings(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**businessDetails:** `*schematichq.BusinessDetailsRequestBody` — Who the invoices Schematic issues come from, printed on each one. They replace the details held, and a field left blank clears it. Left out, they stay as they are. An issued invoice keeps the details it was issued with.
    
</dd>
</dl>

<dl>
<dd>

**defaultCollector:** `*schematichq.Collector` 
    
</dd>
</dl>

<dl>
<dd>

**defaultProviderType:** `*schematichq.BillingProviderType` — The provider that bills new plans and contracts when nothing else names one. Stripe needs a Stripe connection that bills, and Schematic needs Schematic Billing on. Send null to use the connected provider.
    
</dd>
</dl>

<dl>
<dd>

**invoiceEmailMode:** `*schematichq.InvoiceEmailMode` — Who Schematic emails each invoice it finalizes to. customer sends it to the billing email on the invoice and needs invoice_reply_to_email. none sends no invoice email. Left out, it stays as it is.
    
</dd>
</dl>

<dl>
<dd>

**invoiceReplyToEmail:** `*string` — Where a payer's reply to an invoice email goes. Send null to clear it, which needs invoice_email_mode to be none.
    
</dd>
</dl>

<dl>
<dd>

**paymentInstructions:** `*string` — Free text printed under the total of each invoice Schematic issues, such as bank details. Send null to clear it.
    
</dd>
</dl>

<dl>
<dd>

**schematicBillingEnabled:** `*bool` — Whether Schematic can bill new plans in this environment. Turning it off stops new Schematic-billed plans. Companies Schematic already bills stay on Schematic.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpsertBillingSubscription(request) -> *schematichq.UpsertBillingSubscriptionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingSubscriptionRequestBody{
    CancelAtPeriodEnd: true,
    Currency: schematichq.CurrencyAed,
    CustomerExternalID: "customer_external_id",
    Discounts: []*schematichq.BillingSubscriptionDiscount{
        &schematichq.BillingSubscriptionDiscount{
            CouponExternalID: "coupon_external_id",
            ExternalID: "external_id",
            IsActive: true,
            StartedAt: schematichq.MustParseDateTime(
                "2024-01-15T09:30:00Z",
            ),
        },
    },
    ExpiredAt: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    ProductExternalIDs: []*schematichq.BillingProductPricing{
        &schematichq.BillingProductPricing{
            Currency: schematichq.CurrencyAed,
            Interval: "interval",
            Price: int64(1000000),
            PriceExternalID: "price_external_id",
            ProductExternalID: "product_external_id",
            Quantity: int64(1000000),
            UsageType: schematichq.BillingPriceUsageTypeLicensed,
        },
    },
    SubscriptionExternalID: "subscription_external_id",
    TotalPrice: int64(1000000),
}
_, err := client.Billing.UpsertBillingSubscription(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**applicationID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**billingCycleAnchor:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**cancelAt:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**cancelAtPeriodEnd:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**cancellationReason:** `*string` — Why the provider canceled the subscription, such as payment_failed.
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**customerExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**defaultPaymentMethodExternalID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**defaultPaymentMethodID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**discounts:** `[]*schematichq.BillingSubscriptionDiscount` 
    
</dd>
</dl>

<dl>
<dd>

**expiredAt:** `time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**interval:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `map[string]any` 
    
</dd>
</dl>

<dl>
<dd>

**pauseBehavior:** `*schematichq.BillingSubscriptionPauseBehavior` — How the provider treats invoices while payment collection is paused. Omit it to keep the current pause, send null to clear it, or send a behavior to set one.
    
</dd>
</dl>

<dl>
<dd>

**pauseResumesAt:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**periodEnd:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**periodStart:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**productExternalIDs:** `[]*schematichq.BillingProductPricing` 
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**startedAt:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**subscriptionExternalID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**totalPrice:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**trialEnd:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**trialEndSetting:** `*schematichq.BillingSubscriptionTrialEndSetting` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.GetCompanyNativeSubscription(CompanyID) -> *schematichq.GetCompanyNativeSubscriptionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.GetCompanyNativeSubscription(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ApplyCompanyDiscount(CompanyID, request) -> *schematichq.ApplyCompanyDiscountResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ApplyDiscountRequestBody{
    DiscountID: "discount_id",
}
_, err := client.Billing.ApplyCompanyDiscount(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**discountID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**start:** `*schematichq.DiscountStart` — When the discount begins. Defaults to the subscription's next period.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.EndAppliedDiscount(CompanyID, AppliedDiscountID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
err := client.Billing.EndAppliedDiscount(
    context.TODO(),
    "company_id",
    "applied_discount_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**appliedDiscountID:** `string` — applied_discount_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.MoveToDefaultPlan(CompanyID) -> *schematichq.MoveToDefaultPlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.MoveToDefaultPlan(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.MoveStripeToDefaultPlan(CompanyID) -> *schematichq.MoveStripeToDefaultPlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.MoveStripeToDefaultPlan(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.GetCompanyTrial(CompanyID) -> *schematichq.GetCompanyTrialResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.GetCompanyTrial(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.StartCompanyTrial(CompanyID, request) -> *schematichq.StartCompanyTrialResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.StartCompanyTrialRequestBody{
    Cadence: schematichq.BillingProductPriceIntervalDay,
    PlanID: "plan_id",
}
_, err := client.Billing.StartCompanyTrial(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**cadence:** `schematichq.BillingProductPriceInterval` — The unit of how often the plan bills once the trial converts: month or year.
    
</dd>
</dl>

<dl>
<dd>

**cadenceIntervalCount:** `*int64` — How many cadence units one billing period spans. Defaults to 1; use 3 with month for quarterly.
    
</dd>
</dl>

<dl>
<dd>

**endBehavior:** `*schematichq.BillingSubscriptionTrialEndSetting` — What happens when the trial reaches its end date: subscribe starts billing, cancel moves the company off the plan. Defaults to the plan group's trial setting.
    
</dd>
</dl>

<dl>
<dd>

**planID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**trialEnd:** `*time.Time` — When the trial ends. Defaults to the plan's trial length, then the plan group's, then 14 days. Setting it grants the trial even when the company has used its trial before.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpdateCompanyTrial(CompanyID, request) -> *schematichq.UpdateCompanyTrialResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCompanyTrialRequestBody{}
_, err := client.Billing.UpdateCompanyTrial(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**endBehavior:** `*schematichq.BillingSubscriptionTrialEndSetting` 
    
</dd>
</dl>

<dl>
<dd>

**trialEnd:** `*time.Time` — Moves the end of the trial, and the first billing date with it.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ConvertCompanyTrial(CompanyID) -> *schematichq.ConvertCompanyTrialResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.ConvertCompanyTrial(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.EndCompanyTrial(CompanyID) -> *schematichq.EndCompanyTrialResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.EndCompanyTrial(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.GetCompanyUpcomingInvoices(CompanyID) -> *schematichq.GetCompanyUpcomingInvoicesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.GetCompanyUpcomingInvoices(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ListBillingInvoices() -> *schematichq.ListBillingInvoicesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListBillingInvoicesRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    ContractID: schematichq.String(
        "contract_id",
    ),
    DocumentState: schematichq.InvoiceDocumentStateCredited.Ptr(),
    PastDue: schematichq.Bool(
        true,
    ),
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    Status: schematichq.InvoiceStatusDraft.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.ListBillingInvoices(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**contractID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**documentState:** `*schematichq.InvoiceDocumentState` 
    
</dd>
</dl>

<dl>
<dd>

**pastDue:** `*bool` — Only open invoices with an amount left to pay whose due date has passed.
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` — Only invoices from this billing provider. Leave empty for invoices from Schematic and Stripe.
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by invoice number, provider invoice ID or company name.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.InvoiceStatus` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.GetBillingInvoice(InvoiceID) -> *schematichq.GetBillingInvoiceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.GetBillingInvoice(
    context.TODO(),
    "invoice_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ChargeNativeInvoice(InvoiceID) -> *schematichq.ChargeNativeInvoiceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.ChargeNativeInvoice(
    context.TODO(),
    "invoice_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ExportNativeInvoice(InvoiceID) -> string</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.ExportNativeInvoice(
    context.TODO(),
    "invoice_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.FinalizeNativeInvoice(InvoiceID) -> *schematichq.FinalizeNativeInvoiceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.FinalizeNativeInvoice(
    context.TODO(),
    "invoice_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.ReissueNativeInvoiceLink(InvoiceID) -> *schematichq.ReissueNativeInvoiceLinkResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.ReissueNativeInvoiceLink(
    context.TODO(),
    "invoice_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.RevokeNativeInvoiceLink(InvoiceID) -> *schematichq.RevokeNativeInvoiceLinkResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.RevokeNativeInvoiceLink(
    context.TODO(),
    "invoice_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.MarkBillingInvoicePaid(InvoiceID, request) -> *schematichq.MarkBillingInvoicePaidResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.MarkInvoicePaidRequestBody{
    IdempotencyKey: "idempotency_key",
}
_, err := client.Billing.MarkBillingInvoicePaid(
    context.TODO(),
    "invoice_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>

<dl>
<dd>

**amount:** `*int64` — Amount paid, in minor units of the invoice's currency. Leave empty to mark the whole remaining amount as paid.
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `string` — A retry with the same key records the payment once.
    
</dd>
</dl>

<dl>
<dd>

**reference:** `*string` — A note that identifies the payment, such as a bank transfer reference.
    
</dd>
</dl>

<dl>
<dd>

**settledAt:** `*time.Time` — When the payment arrived. Defaults to now, and cannot be in the future.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.UpdateInvoicePaymentOptions(InvoiceID, request) -> *schematichq.UpdateInvoicePaymentOptionsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateInvoicePaymentOptionsRequestBody{
    Collector: schematichq.CollectorExternal,
}
_, err := client.Billing.UpdateInvoicePaymentOptions(
    context.TODO(),
    "invoice_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>

<dl>
<dd>

**collector:** `schematichq.Collector` — Who collects the invoice: external, when you collect it yourself, or stripe_payments, which lets the customer pay by card from the invoice page and charges the card on the billing profile when there is one.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.DownloadNativeInvoicePdf(InvoiceID) -> string</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.DownloadNativeInvoicePdf(
    context.TODO(),
    "invoice_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.VoidNativeInvoice(InvoiceID) -> *schematichq.VoidNativeInvoiceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Billing.VoidNativeInvoice(
    context.TODO(),
    "invoice_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.VoidAndReissueInvoice(InvoiceID, request) -> *schematichq.VoidAndReissueInvoiceResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.VoidAndReissueInvoiceRequestBody{}
_, err := client.Billing.VoidAndReissueInvoice(
    context.TODO(),
    "invoice_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**invoiceID:** `string` — invoice_id
    
</dd>
</dl>

<dl>
<dd>

**sendEmail:** `*bool` — Whether to email the new invoice to the billing email. Defaults to true.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Billing.CountBillingInvoices() -> *schematichq.CountBillingInvoicesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountBillingInvoicesRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    ContractID: schematichq.String(
        "contract_id",
    ),
    DocumentState: schematichq.InvoiceDocumentStateCredited.Ptr(),
    PastDue: schematichq.Bool(
        true,
    ),
    ProviderType: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    Status: schematichq.InvoiceStatusDraft.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Billing.CountBillingInvoices(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**contractID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**documentState:** `*schematichq.InvoiceDocumentState` 
    
</dd>
</dl>

<dl>
<dd>

**pastDue:** `*bool` — Only open invoices with an amount left to pay whose due date has passed.
    
</dd>
</dl>

<dl>
<dd>

**providerType:** `*schematichq.BillingProviderType` — Only invoices from this billing provider. Leave empty for invoices from Schematic and Stripe.
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by invoice number, provider invoice ID or company name.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.InvoiceStatus` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## credits
<details><summary><code>client.Credits.ListBillingCredits() -> *schematichq.ListBillingCreditsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListBillingCreditsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Name: schematichq.String(
        "name",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.ListBillingCredits(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CreateBillingCredit(request) -> *schematichq.CreateBillingCreditResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingCreditRequestBody{
    Currency: schematichq.CurrencyAed,
    Description: "description",
    Name: "name",
}
_, err := client.Credits.CreateBillingCredit(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**burnStrategy:** `*schematichq.BillingCreditBurnStrategy` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**currencyPrices:** `[]*schematichq.CreditCurrencyPriceRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**defaultExpiryUnit:** `*schematichq.BillingCreditExpiryUnit` 
    
</dd>
</dl>

<dl>
<dd>

**defaultExpiryUnitCount:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**defaultRolloverPolicy:** `*schematichq.BillingCreditRolloverPolicy` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**perUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**perUnitPriceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**pluralName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**singularName:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.GetSingleBillingCredit(CreditID) -> *schematichq.GetSingleBillingCreditResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.GetSingleBillingCredit(
    context.TODO(),
    "credit_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditID:** `string` — credit_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.UpdateBillingCredit(CreditID, request) -> *schematichq.UpdateBillingCreditResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateBillingCreditRequestBody{
    Description: "description",
    Name: "name",
}
_, err := client.Credits.UpdateBillingCredit(
    context.TODO(),
    "credit_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditID:** `string` — credit_id
    
</dd>
</dl>

<dl>
<dd>

**burnStrategy:** `*schematichq.BillingCreditBurnStrategy` 
    
</dd>
</dl>

<dl>
<dd>

**currencyPrices:** `[]*schematichq.CreditCurrencyPriceRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**defaultExpiryUnit:** `*schematichq.BillingCreditExpiryUnit` 
    
</dd>
</dl>

<dl>
<dd>

**defaultExpiryUnitCount:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**defaultRolloverPolicy:** `*schematichq.BillingCreditRolloverPolicy` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**perUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**perUnitPriceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**pluralName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**singularName:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.SoftDeleteBillingCredit(CreditID) -> *schematichq.SoftDeleteBillingCreditResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.SoftDeleteBillingCredit(
    context.TODO(),
    "credit_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditID:** `string` — credit_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ListCompanyCreditBalances() -> *schematichq.ListCompanyCreditBalancesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompanyCreditBalancesRequest{
    CompanyID: "company_id",
}
_, err := client.Credits.ListCompanyCreditBalances(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.GetCreditBalanceTimeSeries() -> *schematichq.GetCreditBalanceTimeSeriesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetCreditBalanceTimeSeriesRequest{
    BillingCreditID: "billing_credit_id",
    CompanyID: "company_id",
    EndTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    StartTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
}
_, err := client.Credits.GetCreditBalanceTimeSeries(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingCreditID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `time.Time` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ListCreditBundles() -> *schematichq.ListCreditBundlesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCreditBundlesRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    CreditID: schematichq.String(
        "credit_id",
    ),
    Status: schematichq.BillingCreditBundleStatusActive.Ptr(),
    BundleType: schematichq.String(
        "fixed",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.ListCreditBundles(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**creditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.BillingCreditBundleStatus` 
    
</dd>
</dl>

<dl>
<dd>

**bundleType:** `*schematichq.BillingCreditBundleType` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CreateCreditBundle(request) -> *schematichq.CreateCreditBundleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateCreditBundleRequestBody{
    BundleName: "bundle_name",
    CreditID: "credit_id",
    Currency: schematichq.CurrencyAed,
    PricePerUnit: int64(1000000),
}
_, err := client.Credits.CreateCreditBundle(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**bundleName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**bundleType:** `*schematichq.BillingCreditBundleType` 
    
</dd>
</dl>

<dl>
<dd>

**compatiblePlanIDs:** `[]string` — Plans whose companies may purchase this bundle. Omitted or empty means the bundle is purchasable on every plan.
    
</dd>
</dl>

<dl>
<dd>

**creditID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**currencyPrices:** `[]*schematichq.CreditBundleCurrencyPriceRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**expiryType:** `*schematichq.BillingCreditExpiryType` 
    
</dd>
</dl>

<dl>
<dd>

**expiryUnit:** `*schematichq.BillingCreditExpiryUnit` 
    
</dd>
</dl>

<dl>
<dd>

**expiryUnitCount:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**pricePerUnit:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**pricePerUnitDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**quantity:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.BillingCreditBundleStatus` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.GetCreditBundle(BundleID) -> *schematichq.GetCreditBundleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.GetCreditBundle(
    context.TODO(),
    "bundle_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**bundleID:** `string` — bundle_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.UpdateCreditBundleDetails(BundleID, request) -> *schematichq.UpdateCreditBundleDetailsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCreditBundleDetailsRequestBody{
    BundleName: "bundle_name",
    PricePerUnit: int64(1000000),
}
_, err := client.Credits.UpdateCreditBundleDetails(
    context.TODO(),
    "bundle_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**bundleID:** `string` — bundle_id
    
</dd>
</dl>

<dl>
<dd>

**bundleName:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**compatiblePlanIDs:** `[]string` — Plans whose companies may purchase this bundle. Omitted leaves compatibility unchanged; empty resets the bundle to purchasable on every plan.
    
</dd>
</dl>

<dl>
<dd>

**currencyPrices:** `[]*schematichq.CreditBundleCurrencyPriceRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**expiryType:** `*schematichq.BillingCreditExpiryType` 
    
</dd>
</dl>

<dl>
<dd>

**expiryUnit:** `*schematichq.BillingCreditExpiryUnit` 
    
</dd>
</dl>

<dl>
<dd>

**expiryUnitCount:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**pricePerUnit:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**pricePerUnitDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**quantity:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.BillingCreditBundleStatus` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.DeleteCreditBundle(BundleID) -> *schematichq.DeleteCreditBundleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.DeleteCreditBundle(
    context.TODO(),
    "bundle_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**bundleID:** `string` — bundle_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CountCreditBundles() -> *schematichq.CountCreditBundlesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCreditBundlesRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    CreditID: schematichq.String(
        "credit_id",
    ),
    Status: schematichq.BillingCreditBundleStatusActive.Ptr(),
    BundleType: schematichq.String(
        "fixed",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.CountCreditBundles(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**creditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.BillingCreditBundleStatus` 
    
</dd>
</dl>

<dl>
<dd>

**bundleType:** `*schematichq.BillingCreditBundleType` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ListCompanyCreditOverdrafts() -> *schematichq.ListCompanyCreditOverdraftsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompanyCreditOverdraftsRequest{
    CompanyID: "company_id",
}
_, err := client.Credits.ListCompanyCreditOverdrafts(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — The company whose overdraft limits to list.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.SaveCompanyCreditOverdraft(request) -> *schematichq.SaveCompanyCreditOverdraftResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.SaveCompanyCreditOverdraftRequestBody{
    CompanyID: "company_id",
    CreditID: "credit_id",
}
_, err := client.Credits.SaveCompanyCreditOverdraft(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — The company the limit applies to.
    
</dd>
</dl>

<dl>
<dd>

**creditID:** `string` — The credit the limit applies to.
    
</dd>
</dl>

<dl>
<dd>

**overdraftLimit:** `*float64` — The most the company's balance may go below zero, in credits. Caps the plan's default and any limit the company sets itself; it never raises them. Omit to leave the admin limit as it is.
    
</dd>
</dl>

<dl>
<dd>

**postpaidEnabled:** `*bool` — Whether the company is billed in arrears for this credit. False stops usage at a zero balance; charges already accrued still invoice. Turning it off needs the plan's credit grant to allow it; turning it back on is always allowed. Omit to leave it as it is.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.DeleteCompanyCreditOverdraft(CompanyID, CreditID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
err := client.Credits.DeleteCompanyCreditOverdraft(
    context.TODO(),
    "company_id",
    "credit_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**creditID:** `string` — credit_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CountBillingCredits() -> *schematichq.CountBillingCreditsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountBillingCreditsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Name: schematichq.String(
        "name",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.CountBillingCredits(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.DeductCompanyCredits(request) -> *schematichq.DeductCompanyCreditsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.DeductCompanyCreditsRequestBody{
    CompanyID: "company_id",
    CreditID: "credit_id",
    Quantity: 1.1,
}
_, err := client.Credits.DeductCompanyCredits(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**creditID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**quantity:** `float64` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ZeroOutGrant(GrantID, request) -> *schematichq.ZeroOutGrantResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ZeroOutGrantRequestBody{}
_, err := client.Credits.ZeroOutGrant(
    context.TODO(),
    "grant_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**grantID:** `string` — grant_id
    
</dd>
</dl>

<dl>
<dd>

**reason:** `*schematichq.BillingCreditGrantZeroedOutReason` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.GrantBillingCreditsToCompany(request) -> *schematichq.GrantBillingCreditsToCompanyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateCompanyCreditGrant{
    CompanyID: "company_id",
    CreditID: "credit_id",
    Quantity: int64(1000000),
    Reason: schematichq.BillingCreditGrantReasonAdjustment,
}
_, err := client.Credits.GrantBillingCreditsToCompany(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingPeriodsCount:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**creditBundleID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**creditID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**expiryType:** `*schematichq.BillingCreditExpiryType` 
    
</dd>
</dl>

<dl>
<dd>

**expiryUnit:** `*schematichq.BillingCreditExpiryUnit` 
    
</dd>
</dl>

<dl>
<dd>

**expiryUnitCount:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**quantity:** `int64` 
    
</dd>
</dl>

<dl>
<dd>

**reason:** `schematichq.BillingCreditGrantReason` 
    
</dd>
</dl>

<dl>
<dd>

**renewalEnabled:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**renewalPeriod:** `*schematichq.BillingPlanCreditGrantResetStart` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CountCompanyGrants() -> *schematichq.CountCompanyGrantsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCompanyGrantsRequest{
    CompanyID: "company_id",
    Order: schematichq.CreditGrantSortOrderCreatedAt.Ptr(),
    Dir: schematichq.SortDirectionAsc.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.CountCompanyGrants(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**order:** `*schematichq.CreditGrantSortOrder` 
    
</dd>
</dl>

<dl>
<dd>

**dir:** `*schematichq.SortDirection` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ListCompanyGrants() -> *schematichq.ListCompanyGrantsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompanyGrantsRequest{
    CompanyID: "company_id",
    Order: schematichq.CreditGrantSortOrderCreatedAt.Ptr(),
    Dir: schematichq.SortDirectionAsc.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.ListCompanyGrants(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**order:** `*schematichq.CreditGrantSortOrder` 
    
</dd>
</dl>

<dl>
<dd>

**dir:** `*schematichq.SortDirection` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CountBillingCreditsGrants() -> *schematichq.CountBillingCreditsGrantsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountBillingCreditsGrantsRequest{
    CreditID: schematichq.String(
        "credit_id",
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.CountBillingCreditsGrants(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ListGrantsForCredit() -> *schematichq.ListGrantsForCreditResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListGrantsForCreditRequest{
    CreditID: schematichq.String(
        "credit_id",
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.ListGrantsForCredit(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.AcquireCreditLease(request) -> *schematichq.AcquireCreditLeaseResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.AcquireCreditLeaseRequestBody{
    CompanyID: "company_id",
    CreditTypeID: "credit_type_id",
    RequestedAmount: 1.1,
}
_, err := client.Credits.AcquireCreditLease(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**creditTypeID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — When the hold lapses if the lease is never released; defaults to five minutes from now and may be at most one hour out. The unspent hold is refunded on expiry
    
</dd>
</dl>

<dl>
<dd>

**requestedAmount:** `float64` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user drawing the hold, so a user-scope spend policy applies to it
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ExtendCreditLease(LeaseID, request) -> *schematichq.ExtendCreditLeaseResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ExtendCreditLeaseRequestBody{
    AdditionalAmount: 1.1,
}
_, err := client.Credits.ExtendCreditLease(
    context.TODO(),
    "lease_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**leaseID:** `string` — lease_id
    
</dd>
</dl>

<dl>
<dd>

**additionalAmount:** `float64` 
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — Pushes the lease's expiry out; may be at most one hour from now. Leave unset to keep the expiry the lease already has
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` — A caller-chosen key for safe retries: a second request with the same key returns the lease as it stands instead of growing it again. Keys are unique per environment across every extend
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user drawing the top-up, so a user-scope spend policy applies to it
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ReleaseCreditLease(LeaseID) -> *schematichq.ReleaseCreditLeaseResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.ReleaseCreditLease(
    context.TODO(),
    "lease_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**leaseID:** `string` — lease_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ListBillingPlanCreditGrants() -> *schematichq.ListBillingPlanCreditGrantsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListBillingPlanCreditGrantsRequest{
    CreditID: schematichq.String(
        "credit_id",
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    PlanID: schematichq.String(
        "plan_id",
    ),
    PlanIDs: []*string{
        schematichq.String(
            "plan_ids",
        ),
    },
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    PlanVersionIDs: []*string{
        schematichq.String(
            "plan_version_ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.ListBillingPlanCreditGrants(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CreateBillingPlanCreditGrant(request) -> *schematichq.CreateBillingPlanCreditGrantResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingPlanCreditGrantRequestBody{
    CreditAmount: int64(1000000),
    CreditID: "credit_id",
    PlanID: "plan_id",
    ResetCadence: schematichq.BillingPlanCreditGrantResetCadenceDaily,
    ResetStart: schematichq.BillingPlanCreditGrantResetStartBillingPeriod,
}
_, err := client.Credits.CreateBillingPlanCreditGrant(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.CreateBillingPlanCreditGrantRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.GetSingleBillingPlanCreditGrant(PlanGrantID) -> *schematichq.GetSingleBillingPlanCreditGrantResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.GetSingleBillingPlanCreditGrant(
    context.TODO(),
    "plan_grant_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planGrantID:** `string` — plan_grant_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.UpdateBillingPlanCreditGrant(PlanGrantID, request) -> *schematichq.UpdateBillingPlanCreditGrantResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateBillingPlanCreditGrantRequestBody{
    ResetCadence: schematichq.BillingPlanCreditGrantResetCadenceDaily,
    ResetStart: schematichq.BillingPlanCreditGrantResetStartBillingPeriod,
}
_, err := client.Credits.UpdateBillingPlanCreditGrant(
    context.TODO(),
    "plan_grant_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planGrantID:** `string` — plan_grant_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.UpdateBillingPlanCreditGrantRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.DeleteBillingPlanCreditGrant(PlanGrantID) -> *schematichq.DeleteBillingPlanCreditGrantResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.DeleteBillingPlanCreditGrantRequest{
    ApplyToExisting: schematichq.Bool(
        true,
    ),
}
_, err := client.Credits.DeleteBillingPlanCreditGrant(
    context.TODO(),
    "plan_grant_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planGrantID:** `string` — plan_grant_id
    
</dd>
</dl>

<dl>
<dd>

**applyToExisting:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CountBillingPlanCreditGrants() -> *schematichq.CountBillingPlanCreditGrantsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountBillingPlanCreditGrantsRequest{
    CreditID: schematichq.String(
        "credit_id",
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    PlanID: schematichq.String(
        "plan_id",
    ),
    PlanIDs: []*string{
        schematichq.String(
            "plan_ids",
        ),
    },
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    PlanVersionIDs: []*string{
        schematichq.String(
            "plan_version_ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.CountBillingPlanCreditGrants(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ReserveCredits(request) -> *schematichq.ReserveCreditsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ReserveCreditsRequestBody{
    Amount: 1.1,
    CompanyID: "company_id",
    CreditTypeID: "credit_type_id",
}
_, err := client.Credits.ReserveCredits(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**amount:** `float64` — Credits to hold for the operation. The full amount must be available; a partial hold is never taken
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**creditTypeID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — When the hold lapses if no track event settles it; defaults to one minute from now and may be at most 24 hours out. The unspent hold is refunded on expiry
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` — A caller-chosen key for safe retries: a second request with the same key returns the original reservation instead of taking another hold
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ReleaseCreditReservation(ReservationID) -> *schematichq.ReleaseCreditReservationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.ReleaseCreditReservation(
    context.TODO(),
    "reservation_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**reservationID:** `string` — reservation_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ListCreditSpendPolicies() -> *schematichq.ListCreditSpendPoliciesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCreditSpendPoliciesRequest{
    BillingCreditID: schematichq.String(
        "billing_credit_id",
    ),
    CompanyID: schematichq.String(
        "company_id",
    ),
    ScopeType: schematichq.CreditSpendPolicyScopeCompany.Ptr(),
    UserID: schematichq.String(
        "user_id",
    ),
    UserIDs: []*string{
        schematichq.String(
            "user_ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.ListCreditSpendPolicies(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**scopeType:** `*schematichq.CreditSpendPolicyScope` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**userIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CreateCreditSpendPolicy(request) -> *schematichq.CreateCreditSpendPolicyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateCreditSpendPolicyRequestBody{
    BillingCreditID: "billing_credit_id",
}
_, err := client.Credits.CreateCreditSpendPolicy(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingCreditID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `*string` — The company the cap applies in. Alone, it caps the whole company. With user_id, it caps that user's spend in this company. Required with user_id when the user belongs to more than one company.
    
</dd>
</dl>

<dl>
<dd>

**label:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**maxPerDraw:** `*float64` — The largest number of credits a single draw may spend. Set either this or window_amount.
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` — The user the cap applies to. The user must belong to company_id, and with no company_id, to exactly one company.
    
</dd>
</dl>

<dl>
<dd>

**windowAmount:** `*float64` — The number of credits the company or user may spend in one window. Set either this or max_per_draw.
    
</dd>
</dl>

<dl>
<dd>

**windowUnit:** `*schematichq.CreditSpendWindowUnit` — The window that window_amount applies to: one UTC hour, one UTC day, one week from Monday 00:00 UTC, one calendar month from the 1st 00:00 UTC, or the company's current billing period. billing_period applies to company policies only, and a company without an active subscription falls back to the calendar month. Required with window_amount.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.GetCreditSpendPolicy(SpendPolicyID) -> *schematichq.GetCreditSpendPolicyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.GetCreditSpendPolicy(
    context.TODO(),
    "spend_policy_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**spendPolicyID:** `string` — spend_policy_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.UpdateCreditSpendPolicy(SpendPolicyID, request) -> *schematichq.UpdateCreditSpendPolicyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCreditSpendPolicyRequestBody{}
_, err := client.Credits.UpdateCreditSpendPolicy(
    context.TODO(),
    "spend_policy_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**spendPolicyID:** `string` — spend_policy_id
    
</dd>
</dl>

<dl>
<dd>

**label:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**maxPerDraw:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**windowAmount:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**windowUnit:** `*schematichq.CreditSpendWindowUnit` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.DeleteCreditSpendPolicy(SpendPolicyID) -> *schematichq.DeleteCreditSpendPolicyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.DeleteCreditSpendPolicy(
    context.TODO(),
    "spend_policy_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**spendPolicyID:** `string` — spend_policy_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CountCreditSpendPolicies() -> *schematichq.CountCreditSpendPoliciesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCreditSpendPoliciesRequest{
    BillingCreditID: schematichq.String(
        "billing_credit_id",
    ),
    CompanyID: schematichq.String(
        "company_id",
    ),
    ScopeType: schematichq.CreditSpendPolicyScopeCompany.Ptr(),
    UserID: schematichq.String(
        "user_id",
    ),
    UserIDs: []*string{
        schematichq.String(
            "user_ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.CountCreditSpendPolicies(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**scopeType:** `*schematichq.CreditSpendPolicyScope` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**userIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.GetCreditSpendPolicyUsage() -> *schematichq.GetCreditSpendPolicyUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetCreditSpendPolicyUsageRequest{
    BillingCreditID: schematichq.String(
        "billing_credit_id",
    ),
    CompanyID: "company_id",
    UserIDs: []*string{
        schematichq.String(
            "user_ids",
        ),
    },
}
_, err := client.Credits.GetCreditSpendPolicyUsage(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**userIDs:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.ListCreditEventLedger() -> *schematichq.ListCreditEventLedgerResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCreditEventLedgerRequest{
    BillingCreditID: schematichq.String(
        "billing_credit_id",
    ),
    CompanyID: "company_id",
    EndTime: schematichq.String(
        "end_time",
    ),
    EventType: schematichq.CreditEventTypeAdjustment.Ptr(),
    FeatureID: schematichq.String(
        "feature_id",
    ),
    SourceEventID: schematichq.String(
        "source_event_id",
    ),
    StartTime: schematichq.String(
        "start_time",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.ListCreditEventLedger(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**eventType:** `*schematichq.CreditEventType` 
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sourceEventID:** `*string` — Return only entries drawn by this track or inference event. Pass the event ID that POST /events returned for it.
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.GetCreditEventLedgerEntry(LedgerEntryID) -> *schematichq.GetCreditEventLedgerEntryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Credits.GetCreditEventLedgerEntry(
    context.TODO(),
    "ledger_entry_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ledgerEntryID:** `string` — ledger_entry_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Credits.CountCreditEventLedger() -> *schematichq.CountCreditEventLedgerResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCreditEventLedgerRequest{
    BillingCreditID: schematichq.String(
        "billing_credit_id",
    ),
    CompanyID: "company_id",
    EndTime: schematichq.String(
        "end_time",
    ),
    EventType: schematichq.CreditEventTypeAdjustment.Ptr(),
    FeatureID: schematichq.String(
        "feature_id",
    ),
    SourceEventID: schematichq.String(
        "source_event_id",
    ),
    StartTime: schematichq.String(
        "start_time",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Credits.CountCreditEventLedger(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**eventType:** `*schematichq.CreditEventType` 
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**sourceEventID:** `*string` — Return only entries drawn by this track or inference event. Pass the event ID that POST /events returned for it.
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## catalogs
<details><summary><code>client.Catalogs.ListCatalogs() -> *schematichq.ListCatalogsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCatalogsRequest{
    IsDefault: schematichq.Bool(
        true,
    ),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Catalogs.ListCatalogs(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**isDefault:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by catalog name
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.CreateCatalog(request) -> *schematichq.CreateCatalogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateCatalogRequestBody{
    Name: "name",
}
_, err := client.Catalogs.CreateCatalog(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.GetCatalog(CatalogID) -> *schematichq.GetCatalogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Catalogs.GetCatalog(
    context.TODO(),
    "catalog_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.UpdateCatalog(CatalogID, request) -> *schematichq.UpdateCatalogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCatalogRequestBody{}
_, err := client.Catalogs.UpdateCatalog(
    context.TODO(),
    "catalog_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**isDefault:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.DeleteCatalog(CatalogID) -> *schematichq.DeleteCatalogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Catalogs.DeleteCatalog(
    context.TODO(),
    "catalog_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.GetConfiguration(CatalogID) -> *schematichq.GetConfigurationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Catalogs.GetConfiguration(
    context.TODO(),
    "catalog_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.UpdateConfiguration(CatalogID, request) -> *schematichq.UpdateConfigurationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCatalogConfigurationRequestBody{}
_, err := client.Catalogs.UpdateConfiguration(
    context.TODO(),
    "catalog_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>

<dl>
<dd>

**billingProvider:** `*schematichq.BillingProviderType` — Who bills this catalog's plans in the request environment: stripe or schematic. The catalog then offers only the plans, add-ons and credit bundles that provider bills, and plans that bill nothing. Send null to offer them all.
    
</dd>
</dl>

<dl>
<dd>

**customCreditAmounts:** `[]*schematichq.CatalogCustomCreditAmount` — Credit types buyers may purchase in any amount, one entry per credit type, replacing the request environment's rules. An empty list turns the rule off.
    
</dd>
</dl>

<dl>
<dd>

**customPlanCtaText:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customPlanCtaURL:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customPlanPriceText:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**customPlansVisible:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**orderedAddOns:** `[]*schematichq.CatalogConfigOrderedPlan` 
    
</dd>
</dl>

<dl>
<dd>

**orderedBundles:** `[]*schematichq.CatalogConfigOrderedBundle` 
    
</dd>
</dl>

<dl>
<dd>

**orderedPlans:** `[]*schematichq.CatalogConfigOrderedPlan` 
    
</dd>
</dl>

<dl>
<dd>

**pricingModel:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**pricingURL:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.GetCreditBundlesInCatalog(CatalogID) -> *schematichq.GetCreditBundlesInCatalogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Catalogs.GetCreditBundlesInCatalog(
    context.TODO(),
    "catalog_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.AddCreditBundle(CatalogID, CreditBundleID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
err := client.Catalogs.AddCreditBundle(
    context.TODO(),
    "catalog_id",
    "credit_bundle_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>

<dl>
<dd>

**creditBundleID:** `string` — credit_bundle_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.RemoveCreditBundle(CatalogID, CreditBundleID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
err := client.Catalogs.RemoveCreditBundle(
    context.TODO(),
    "catalog_id",
    "credit_bundle_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>

<dl>
<dd>

**creditBundleID:** `string` — credit_bundle_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.GetDerivedFeatures(CatalogID) -> *schematichq.GetDerivedFeaturesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Catalogs.GetDerivedFeatures(
    context.TODO(),
    "catalog_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.GetPlansInCatalog(CatalogID) -> *schematichq.GetPlansInCatalogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Catalogs.GetPlansInCatalog(
    context.TODO(),
    "catalog_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.AddPlan(CatalogID, PlanID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
err := client.Catalogs.AddPlan(
    context.TODO(),
    "catalog_id",
    "plan_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.RemovePlan(CatalogID, PlanID) -> error</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
err := client.Catalogs.RemovePlan(
    context.TODO(),
    "catalog_id",
    "plan_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.GetPublicCatalog() -> *schematichq.GetPublicCatalogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Catalogs.GetPublicCatalog(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Catalogs.GetPublicCatalogByID(CatalogID) -> *schematichq.GetPublicCatalogByIDResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Catalogs.GetPublicCatalogByID(
    context.TODO(),
    "catalog_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**catalogID:** `string` — catalog_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## checkout
<details><summary><code>client.Checkout.Internal(request) -> *schematichq.CheckoutInternalResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ChangeSubscriptionInternalRequestBody{
    AddOnIDs: []*schematichq.UpdateAddOnRequestBody{
        &schematichq.UpdateAddOnRequestBody{
            AddOnID: "add_on_id",
            PriceID: "price_id",
        },
    },
    AutoTopupOverrides: []*schematichq.UpdateAutoTopupOverrideRequestBody{
        &schematichq.UpdateAutoTopupOverrideRequestBody{
            PlanCreditGrantID: "plan_credit_grant_id",
        },
    },
    CompanyID: "company_id",
    CreditBundles: []*schematichq.UpdateCreditBundleRequestBody{
        &schematichq.UpdateCreditBundleRequestBody{
            BundleID: "bundle_id",
            Quantity: int64(1000000),
        },
    },
    CustomCreditAmounts: []*schematichq.UpdateCustomCreditAmountRequestBody{
        &schematichq.UpdateCustomCreditAmountRequestBody{
            CatalogID: "catalog_id",
            CreditID: "credit_id",
            Quantity: int64(1000000),
        },
    },
    CustomFieldValues: []*schematichq.CheckoutFieldValue{
        &schematichq.CheckoutFieldValue{
            ID: "id",
            Value: "value",
        },
    },
    NewPlanID: "new_plan_id",
    NewPriceID: "new_price_id",
    PayInAdvance: []*schematichq.UpdatePayInAdvanceRequestBody{
        &schematichq.UpdatePayInAdvanceRequestBody{
            PriceID: "price_id",
            Quantity: int64(1000000),
        },
    },
    SkipTrial: true,
}
_, err := client.Checkout.Internal(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.ChangeSubscriptionInternalRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.GetCheckoutData(request) -> *schematichq.GetCheckoutDataResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CheckoutDataRequestBody{
    CompanyID: "company_id",
}
_, err := client.Checkout.GetCheckoutData(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**selectedPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**selectedPlanVersionID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.PreviewCheckoutInternal(request) -> *schematichq.PreviewCheckoutInternalResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ChangeSubscriptionInternalRequestBody{
    AddOnIDs: []*schematichq.UpdateAddOnRequestBody{
        &schematichq.UpdateAddOnRequestBody{
            AddOnID: "add_on_id",
            PriceID: "price_id",
        },
    },
    AutoTopupOverrides: []*schematichq.UpdateAutoTopupOverrideRequestBody{
        &schematichq.UpdateAutoTopupOverrideRequestBody{
            PlanCreditGrantID: "plan_credit_grant_id",
        },
    },
    CompanyID: "company_id",
    CreditBundles: []*schematichq.UpdateCreditBundleRequestBody{
        &schematichq.UpdateCreditBundleRequestBody{
            BundleID: "bundle_id",
            Quantity: int64(1000000),
        },
    },
    CustomCreditAmounts: []*schematichq.UpdateCustomCreditAmountRequestBody{
        &schematichq.UpdateCustomCreditAmountRequestBody{
            CatalogID: "catalog_id",
            CreditID: "credit_id",
            Quantity: int64(1000000),
        },
    },
    CustomFieldValues: []*schematichq.CheckoutFieldValue{
        &schematichq.CheckoutFieldValue{
            ID: "id",
            Value: "value",
        },
    },
    NewPlanID: "new_plan_id",
    NewPriceID: "new_price_id",
    PayInAdvance: []*schematichq.UpdatePayInAdvanceRequestBody{
        &schematichq.UpdatePayInAdvanceRequestBody{
            PriceID: "price_id",
            Quantity: int64(1000000),
        },
    },
    SkipTrial: true,
}
_, err := client.Checkout.PreviewCheckoutInternal(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.ChangeSubscriptionInternalRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.GetCompanyBillingDetails(CompanyID) -> *schematichq.GetCompanyBillingDetailsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Checkout.GetCompanyBillingDetails(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.UpdateCompanyBillingDetails(CompanyID, request) -> *schematichq.UpdateCompanyBillingDetailsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCompanyBillingDetailsRequestBody{
    Values: []*schematichq.CheckoutFieldValue{
        &schematichq.CheckoutFieldValue{
            ID: "id",
            Value: "value",
        },
    },
}
_, err := client.Checkout.UpdateCompanyBillingDetails(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**address:** `*schematichq.CustomerBillingAddress` 
    
</dd>
</dl>

<dl>
<dd>

**email:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**legalName:** `*string` — The legal entity a Schematic invoice is addressed to, in place of the company name. A blank one clears it. Stripe does not receive it.
    
</dd>
</dl>

<dl>
<dd>

**phone:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**taxID:** `*schematichq.TaxIDInput` 
    
</dd>
</dl>

<dl>
<dd>

**values:** `[]*schematichq.CheckoutFieldValue` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.ManagePlan(request) -> *schematichq.ManagePlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ManagePlanRequest{
    AddOnSelections: []*schematichq.PlanSelection{
        &schematichq.PlanSelection{
            PlanID: "plan_id",
        },
    },
    CompanyID: "company_id",
    CreditBundles: []*schematichq.UpdateCreditBundleRequestBody{
        &schematichq.UpdateCreditBundleRequestBody{
            BundleID: "bundle_id",
            Quantity: int64(1000000),
        },
    },
    CustomFieldValues: []*schematichq.CheckoutFieldValue{
        &schematichq.CheckoutFieldValue{
            ID: "id",
            Value: "value",
        },
    },
    PayInAdvanceEntitlements: []*schematichq.UpdatePayInAdvanceRequestBody{
        &schematichq.UpdatePayInAdvanceRequestBody{
            PriceID: "price_id",
            Quantity: int64(1000000),
        },
    },
}
_, err := client.Checkout.ManagePlan(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.ManagePlanRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.PreviewManagePlan(request) -> *schematichq.PreviewManagePlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ManagePlanRequest{
    AddOnSelections: []*schematichq.PlanSelection{
        &schematichq.PlanSelection{
            PlanID: "plan_id",
        },
    },
    CompanyID: "company_id",
    CreditBundles: []*schematichq.UpdateCreditBundleRequestBody{
        &schematichq.UpdateCreditBundleRequestBody{
            BundleID: "bundle_id",
            Quantity: int64(1000000),
        },
    },
    CustomFieldValues: []*schematichq.CheckoutFieldValue{
        &schematichq.CheckoutFieldValue{
            ID: "id",
            Value: "value",
        },
    },
    PayInAdvanceEntitlements: []*schematichq.UpdatePayInAdvanceRequestBody{
        &schematichq.UpdatePayInAdvanceRequestBody{
            PriceID: "price_id",
            Quantity: int64(1000000),
        },
    },
}
_, err := client.Checkout.PreviewManagePlan(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.ManagePlanRequest` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.CancelSubscription(request) -> *schematichq.CancelSubscriptionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CancelSubscriptionRequest{
    CompanyID: "company_id",
}
_, err := client.Checkout.CancelSubscription(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**cancelImmediately:** `*bool` — If false, subscription cancels at period end. Defaults to true.
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**prorate:** `*bool` — If true and cancel_immediately is true, issue prorated credit. Defaults to true.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.PauseSubscription(request) -> *schematichq.PauseSubscriptionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.PauseSubscriptionRequest{
    CompanyID: "company_id",
    Months: int64(1000000),
}
_, err := client.Checkout.PauseSubscription(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**months:** `int64` — How many months to pause for, counted from the end of the current billing period. Between 1 and 6.
    
</dd>
</dl>

<dl>
<dd>

**subscriptionExternalID:** `*string` — The payment provider's ID for the subscription to pause. Required when the company has more than one subscription; otherwise defaults to its only one.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.ResumeSubscription(request) -> *schematichq.ResumeSubscriptionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ResumeSubscriptionRequest{
    CompanyID: "company_id",
}
_, err := client.Checkout.ResumeSubscription(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**subscriptionExternalID:** `*string` — The payment provider's ID for the subscription to resume. Required when the company has more than one subscription; otherwise defaults to its only one.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Checkout.UpdateCustomerSubscriptionTrialEnd(SubscriptionID, request) -> *schematichq.UpdateCustomerSubscriptionTrialEndResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateTrialEndRequestBody{}
_, err := client.Checkout.UpdateCustomerSubscriptionTrialEnd(
    context.TODO(),
    "subscription_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**subscriptionID:** `string` — subscription_id
    
</dd>
</dl>

<dl>
<dd>

**trialEnd:** `*time.Time` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## companies
<details><summary><code>client.Companies.ListCompanies() -> *schematichq.ListCompaniesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompaniesRequest{
    CancelAtPeriodEnd: schematichq.Bool(
        true,
    ),
    CompanyType: schematichq.String(
        "company_type",
    ),
    CreditTypeIDs: []*string{
        schematichq.String(
            "credit_type_ids",
        ),
    },
    ExcludeChildren: schematichq.Bool(
        true,
    ),
    HasScheduledDowngrade: schematichq.Bool(
        true,
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    MonetizedSubscriptions: schematichq.Bool(
        true,
    ),
    ParentID: schematichq.String(
        "parent_id",
    ),
    PlanID: schematichq.String(
        "plan_id",
    ),
    PlanIDs: []*string{
        schematichq.String(
            "plan_ids",
        ),
    },
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    PlanVersionIDs: []*string{
        schematichq.String(
            "plan_version_ids",
        ),
    },
    PlanVersionUnpublished: schematichq.Bool(
        true,
    ),
    Q: schematichq.String(
        "q",
    ),
    SortOrderColumn: schematichq.String(
        "sort_order_column",
    ),
    SortOrderDirection: schematichq.SortDirectionAsc.Ptr(),
    SubscriptionStatuses: []*schematichq.SubscriptionStatus{
        schematichq.SubscriptionStatusActive.Ptr(),
    },
    SubscriptionTypes: []*schematichq.SubscriptionType{
        schematichq.SubscriptionTypeFree.Ptr(),
    },
    WithEntitlementFor: schematichq.String(
        "with_entitlement_for",
    ),
    WithoutFeatureOverrideFor: schematichq.String(
        "without_feature_override_for",
    ),
    WithoutPlan: schematichq.Bool(
        true,
    ),
    WithoutSubscription: schematichq.Bool(
        true,
    ),
    WithSubscription: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.ListCompanies(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**cancelAtPeriodEnd:** `*bool` — If true, filter companies with an active subscription that is set to cancel at the end of the current period; if false, filter companies without one
    
</dd>
</dl>

<dl>
<dd>

**companyType:** `*string` — Filter companies by their type label
    
</dd>
</dl>

<dl>
<dd>

**creditTypeIDs:** `*string` — Filter companies by one or more credit type IDs (each ID starts with bcrd_)
    
</dd>
</dl>

<dl>
<dd>

**excludeChildren:** `*bool` — If true, leave out companies that have a parent. Ignored when parent_id or ids is set.
    
</dd>
</dl>

<dl>
<dd>

**hasScheduledDowngrade:** `*bool` — If true, filter companies that have a pending scheduled downgrade; if false, filter companies that do not
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` — Filter companies by multiple company IDs (starts with comp_)
    
</dd>
</dl>

<dl>
<dd>

**monetizedSubscriptions:** `*bool` — Filter companies that have monetized subscriptions
    
</dd>
</dl>

<dl>
<dd>

**parentID:** `*string` — Filter to the children of this company (starts with comp_)
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` — Filter companies by plan ID (starts with plan_)
    
</dd>
</dl>

<dl>
<dd>

**planIDs:** `*string` — Filter companies by one or more plan IDs (each ID starts with plan_)
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter companies by plan version ID (starts with plvr_)
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDs:** `*string` — Filter companies by one or more plan version IDs (each ID starts with plvr_). Takes precedence over plan_version_id when set.
    
</dd>
</dl>

<dl>
<dd>

**planVersionUnpublished:** `*bool` — Filter companies assigned to a plan version that is no longer published, meaning the plan has since moved on to a newer version
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for companies by name, keys or string traits
    
</dd>
</dl>

<dl>
<dd>

**sortOrderColumn:** `*string` — Column to sort by (e.g. name, created_at, last_seen_at)
    
</dd>
</dl>

<dl>
<dd>

**sortOrderDirection:** `*schematichq.SortDirection` — Direction to sort by (asc or desc)
    
</dd>
</dl>

<dl>
<dd>

**subscriptionStatuses:** `*schematichq.SubscriptionStatus` — Filter companies by one or more subscription statuses
    
</dd>
</dl>

<dl>
<dd>

**subscriptionTypes:** `*schematichq.SubscriptionType` — Filter companies by one or more subscription types
    
</dd>
</dl>

<dl>
<dd>

**withEntitlementFor:** `*string` — Filter companies that have an entitlement (plan entitlement or company override) for the specified feature ID
    
</dd>
</dl>

<dl>
<dd>

**withoutFeatureOverrideFor:** `*string` — Filter out companies that have an unexpired company override for the specified feature ID
    
</dd>
</dl>

<dl>
<dd>

**withoutPlan:** `*bool` — Filter out companies that have a plan
    
</dd>
</dl>

<dl>
<dd>

**withoutSubscription:** `*bool` — Filter out companies that have a subscription
    
</dd>
</dl>

<dl>
<dd>

**withSubscription:** `*bool` — Filter companies that have a subscription
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.UpsertCompany(request) -> *schematichq.UpsertCompanyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertCompanyRequestBody{
    Keys: map[string]string{
        "key": "value",
    },
}
_, err := client.Companies.UpsertCompany(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.UpsertCompanyRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetCompany(CompanyID) -> *schematichq.GetCompanyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.GetCompany(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.DeleteCompany(CompanyID) -> *schematichq.DeleteCompanyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.DeleteCompanyRequest{
    CancelSubscription: schematichq.Bool(
        true,
    ),
    Prorate: schematichq.Bool(
        true,
    ),
}
_, err := client.Companies.DeleteCompany(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**cancelSubscription:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**prorate:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetCompanyInferenceCost(CompanyID) -> *schematichq.GetCompanyInferenceCostResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetCompanyInferenceCostRequest{
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
}
_, err := client.Companies.GetCompanyInferenceCost(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` — End of the window (exclusive). Pass together with start_time; when both are omitted, the company's current billing period is used
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` — Start of the window (inclusive). Pass together with end_time; when both are omitted, the company's current billing period is used
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetCompanyInferenceUsage(CompanyID) -> *schematichq.GetCompanyInferenceUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetCompanyInferenceUsageRequest{
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    EventSubtype: schematichq.String(
        "event_subtype",
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
}
_, err := client.Companies.GetCompanyInferenceUsage(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` — End of the window (exclusive). Pass together with start_time; when both are omitted, the company's current billing period is used
    
</dd>
</dl>

<dl>
<dd>

**eventSubtype:** `*string` — The inference event label to read, as set on an inference feature's event_subtype. Omit to read every label together
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` — Start of the window (inclusive). Pass together with end_time; when both are omitted, the company's current billing period is used
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.SetCompanyParent(CompanyID, request) -> *schematichq.SetCompanyParentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.SetCompanyParentRequestBody{}
_, err := client.Companies.SetCompanyParent(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**parentCompanyID:** `*string` — The ID of the parent company (starts with comp_). Send this or parent_keys.
    
</dd>
</dl>

<dl>
<dd>

**parentKeys:** `map[string]string` — Keys that identify the parent company. Send this or parent_company_id.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.ClearCompanyParent(CompanyID) -> *schematichq.ClearCompanyParentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.ClearCompanyParent(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CountCompanies() -> *schematichq.CountCompaniesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCompaniesRequest{
    CancelAtPeriodEnd: schematichq.Bool(
        true,
    ),
    CompanyType: schematichq.String(
        "company_type",
    ),
    CreditTypeIDs: []*string{
        schematichq.String(
            "credit_type_ids",
        ),
    },
    ExcludeChildren: schematichq.Bool(
        true,
    ),
    HasScheduledDowngrade: schematichq.Bool(
        true,
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    MonetizedSubscriptions: schematichq.Bool(
        true,
    ),
    ParentID: schematichq.String(
        "parent_id",
    ),
    PlanID: schematichq.String(
        "plan_id",
    ),
    PlanIDs: []*string{
        schematichq.String(
            "plan_ids",
        ),
    },
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    PlanVersionIDs: []*string{
        schematichq.String(
            "plan_version_ids",
        ),
    },
    PlanVersionUnpublished: schematichq.Bool(
        true,
    ),
    Q: schematichq.String(
        "q",
    ),
    SortOrderColumn: schematichq.String(
        "sort_order_column",
    ),
    SortOrderDirection: schematichq.SortDirectionAsc.Ptr(),
    SubscriptionStatuses: []*schematichq.SubscriptionStatus{
        schematichq.SubscriptionStatusActive.Ptr(),
    },
    SubscriptionTypes: []*schematichq.SubscriptionType{
        schematichq.SubscriptionTypeFree.Ptr(),
    },
    WithEntitlementFor: schematichq.String(
        "with_entitlement_for",
    ),
    WithoutFeatureOverrideFor: schematichq.String(
        "without_feature_override_for",
    ),
    WithoutPlan: schematichq.Bool(
        true,
    ),
    WithoutSubscription: schematichq.Bool(
        true,
    ),
    WithSubscription: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.CountCompanies(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**cancelAtPeriodEnd:** `*bool` — If true, filter companies with an active subscription that is set to cancel at the end of the current period; if false, filter companies without one
    
</dd>
</dl>

<dl>
<dd>

**companyType:** `*string` — Filter companies by their type label
    
</dd>
</dl>

<dl>
<dd>

**creditTypeIDs:** `*string` — Filter companies by one or more credit type IDs (each ID starts with bcrd_)
    
</dd>
</dl>

<dl>
<dd>

**excludeChildren:** `*bool` — If true, leave out companies that have a parent. Ignored when parent_id or ids is set.
    
</dd>
</dl>

<dl>
<dd>

**hasScheduledDowngrade:** `*bool` — If true, filter companies that have a pending scheduled downgrade; if false, filter companies that do not
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` — Filter companies by multiple company IDs (starts with comp_)
    
</dd>
</dl>

<dl>
<dd>

**monetizedSubscriptions:** `*bool` — Filter companies that have monetized subscriptions
    
</dd>
</dl>

<dl>
<dd>

**parentID:** `*string` — Filter to the children of this company (starts with comp_)
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` — Filter companies by plan ID (starts with plan_)
    
</dd>
</dl>

<dl>
<dd>

**planIDs:** `*string` — Filter companies by one or more plan IDs (each ID starts with plan_)
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter companies by plan version ID (starts with plvr_)
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDs:** `*string` — Filter companies by one or more plan version IDs (each ID starts with plvr_). Takes precedence over plan_version_id when set.
    
</dd>
</dl>

<dl>
<dd>

**planVersionUnpublished:** `*bool` — Filter companies assigned to a plan version that is no longer published, meaning the plan has since moved on to a newer version
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for companies by name, keys or string traits
    
</dd>
</dl>

<dl>
<dd>

**sortOrderColumn:** `*string` — Column to sort by (e.g. name, created_at, last_seen_at)
    
</dd>
</dl>

<dl>
<dd>

**sortOrderDirection:** `*schematichq.SortDirection` — Direction to sort by (asc or desc)
    
</dd>
</dl>

<dl>
<dd>

**subscriptionStatuses:** `*schematichq.SubscriptionStatus` — Filter companies by one or more subscription statuses
    
</dd>
</dl>

<dl>
<dd>

**subscriptionTypes:** `*schematichq.SubscriptionType` — Filter companies by one or more subscription types
    
</dd>
</dl>

<dl>
<dd>

**withEntitlementFor:** `*string` — Filter companies that have an entitlement (plan entitlement or company override) for the specified feature ID
    
</dd>
</dl>

<dl>
<dd>

**withoutFeatureOverrideFor:** `*string` — Filter out companies that have an unexpired company override for the specified feature ID
    
</dd>
</dl>

<dl>
<dd>

**withoutPlan:** `*bool` — Filter out companies that have a plan
    
</dd>
</dl>

<dl>
<dd>

**withoutSubscription:** `*bool` — Filter out companies that have a subscription
    
</dd>
</dl>

<dl>
<dd>

**withSubscription:** `*bool` — Filter companies that have a subscription
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CreateCompany(request) -> *schematichq.CreateCompanyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertCompanyRequestBody{
    Keys: map[string]string{
        "key": "value",
    },
}
_, err := client.Companies.CreateCompany(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.UpsertCompanyRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.DeleteCompanyByKeys(request) -> *schematichq.DeleteCompanyByKeysResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.KeysRequestBody{
    Keys: map[string]string{
        "key": "value",
    },
}
_, err := client.Companies.DeleteCompanyByKeys(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.KeysRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.LookupCompany() -> *schematichq.LookupCompanyResponse</code></summary>
<dl>
<dd>

#### 📝 Description

<dl>
<dd>

<dl>
<dd>

Company lookup is determined to resolve a company from its keys, similar to how many of our other apis work. 
The following approaches will all work to resolve a company and any of them are appropriate:
1. `/companies/lookup?keys={"foo": "bar", "fizz": "buzz"}`
2. `/companies/lookup?keys[foo]=bar&keys[fizz]=buzz`
2. `/companies/lookup?foo=bar&fizz=buzz`
</dd>
</dl>
</dd>
</dl>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.LookupCompanyRequest{
    Keys: map[string]string{
        "keys": "keys",
    },
}
_, err := client.Companies.LookupCompany(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**keys:** `map[string]string` — Key/value pairs
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetCompanyBillingEntity() -> *schematichq.GetCompanyBillingEntityResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetCompanyBillingEntityRequest{
    CompanyID: "company_id",
}
_, err := client.Companies.GetCompanyBillingEntity(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetBillingEntitySettings(CompanyID) -> *schematichq.GetBillingEntitySettingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.GetBillingEntitySettings(
    context.TODO(),
    "company_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.UpdateBillingEntitySettings(CompanyID, request) -> *schematichq.UpdateBillingEntitySettingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateBillingEntitySettingsRequestBody{}
_, err := client.Companies.UpdateBillingEntitySettings(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**childrenMayChangePlan:** `*bool` — Whether the companies this company pays for may change their own plan and add-ons in components. The change is billed to this company. When false, they may only cancel.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetBillingEntityChildSubscriptions() -> *schematichq.GetBillingEntityChildSubscriptionsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetBillingEntityChildSubscriptionsRequest{
    CompanyID: "company_id",
}
_, err := client.Companies.GetBillingEntityChildSubscriptions(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.ListCompanyMemberships() -> *schematichq.ListCompanyMembershipsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompanyMembershipsRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    UserID: schematichq.String(
        "user_id",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.ListCompanyMemberships(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetOrCreateCompanyMembership(request) -> *schematichq.GetOrCreateCompanyMembershipResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetOrCreateCompanyMembershipRequestBody{
    CompanyID: "company_id",
    UserID: "user_id",
}
_, err := client.Companies.GetOrCreateCompanyMembership(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.DeleteCompanyMembership(CompanyMembershipID) -> *schematichq.DeleteCompanyMembershipResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.DeleteCompanyMembership(
    context.TODO(),
    "company_membership_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyMembershipID:** `string` — company_membership_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetActiveCompanySubscription() -> *schematichq.GetActiveCompanySubscriptionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetActiveCompanySubscriptionRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    CompanyIDs: []*string{
        schematichq.String(
            "company_ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.GetActiveCompanySubscription(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.UpsertCompanyTrait(request) -> *schematichq.UpsertCompanyTraitResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertTraitRequestBody{
    Keys: map[string]string{
        "key": "value",
    },
    Trait: "trait",
}
_, err := client.Companies.UpsertCompanyTrait(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.UpsertTraitRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.ListEntityKeyDefinitions() -> *schematichq.ListEntityKeyDefinitionsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListEntityKeyDefinitionsRequest{
    EntityType: schematichq.EntityTypeCompany.Ptr(),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.ListEntityKeyDefinitions(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityType:** `*schematichq.EntityType` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.DeleteEntityKeyDefinition(EntityKeyDefinitionID) -> *schematichq.DeleteEntityKeyDefinitionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.DeleteEntityKeyDefinition(
    context.TODO(),
    "entity_key_definition_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityKeyDefinitionID:** `string` — entity_key_definition_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CountEntityKeyDefinitions() -> *schematichq.CountEntityKeyDefinitionsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountEntityKeyDefinitionsRequest{
    EntityType: schematichq.EntityTypeCompany.Ptr(),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.CountEntityKeyDefinitions(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityType:** `*schematichq.EntityType` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CountEntityKeys() -> *schematichq.CountEntityKeysResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountEntityKeysRequest{
    DefinitionID: schematichq.String(
        "definition_id",
    ),
    EntityType: schematichq.EntityTypeCompany.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.CountEntityKeys(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**definitionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**entityType:** `*schematichq.EntityType` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.ListEntityTraitDefinitions() -> *schematichq.ListEntityTraitDefinitionsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListEntityTraitDefinitionsRequest{
    EntityType: schematichq.EntityTypeCompany.Ptr(),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    TraitType: schematichq.TraitTypeBoolean.Ptr(),
    TraitTypes: []*schematichq.TraitType{
        schematichq.TraitTypeBoolean.Ptr(),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.ListEntityTraitDefinitions(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityType:** `*schematichq.EntityType` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitType:** `*schematichq.TraitType` 
    
</dd>
</dl>

<dl>
<dd>

**traitTypes:** `*schematichq.TraitType` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetOrCreateEntityTraitDefinition(request) -> *schematichq.GetOrCreateEntityTraitDefinitionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateEntityTraitDefinitionRequestBody{
    EntityType: schematichq.EntityTypeCompany,
    Hierarchy: []string{
        "hierarchy",
    },
    TraitType: schematichq.TraitTypeBoolean,
}
_, err := client.Companies.GetOrCreateEntityTraitDefinition(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**displayName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**entityType:** `schematichq.EntityType` 
    
</dd>
</dl>

<dl>
<dd>

**hierarchy:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**traitType:** `schematichq.TraitType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetEntityTraitDefinition(EntityTraitDefinitionID) -> *schematichq.GetEntityTraitDefinitionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.GetEntityTraitDefinition(
    context.TODO(),
    "entity_trait_definition_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityTraitDefinitionID:** `string` — entity_trait_definition_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.UpdateEntityTraitDefinition(EntityTraitDefinitionID, request) -> *schematichq.UpdateEntityTraitDefinitionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateEntityTraitDefinitionRequestBody{
    TraitType: schematichq.TraitTypeBoolean,
}
_, err := client.Companies.UpdateEntityTraitDefinition(
    context.TODO(),
    "entity_trait_definition_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityTraitDefinitionID:** `string` — entity_trait_definition_id
    
</dd>
</dl>

<dl>
<dd>

**displayName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitType:** `schematichq.TraitType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.DeleteEntityTraitDefinition(EntityTraitDefinitionID) -> *schematichq.DeleteEntityTraitDefinitionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.DeleteEntityTraitDefinition(
    context.TODO(),
    "entity_trait_definition_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityTraitDefinitionID:** `string` — entity_trait_definition_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetEntityTraitDefinitionUsage(EntityTraitDefinitionID) -> *schematichq.GetEntityTraitDefinitionUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.GetEntityTraitDefinitionUsage(
    context.TODO(),
    "entity_trait_definition_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityTraitDefinitionID:** `string` — entity_trait_definition_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CountEntityTraitDefinitions() -> *schematichq.CountEntityTraitDefinitionsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountEntityTraitDefinitionsRequest{
    EntityType: schematichq.EntityTypeCompany.Ptr(),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    TraitType: schematichq.TraitTypeBoolean.Ptr(),
    TraitTypes: []*schematichq.TraitType{
        schematichq.TraitTypeBoolean.Ptr(),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.CountEntityTraitDefinitions(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**entityType:** `*schematichq.EntityType` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitType:** `*schematichq.TraitType` 
    
</dd>
</dl>

<dl>
<dd>

**traitTypes:** `*schematichq.TraitType` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetEntityTraitValues() -> *schematichq.GetEntityTraitValuesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetEntityTraitValuesRequest{
    DefinitionID: "definition_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.GetEntityTraitValues(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**definitionID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CountEntityTraits() -> *schematichq.CountEntityTraitsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountEntityTraitsRequest{
    DefinitionID: schematichq.String(
        "definition_id",
    ),
    EntityType: schematichq.EntityTypeCompany.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.CountEntityTraits(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**definitionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**entityType:** `*schematichq.EntityType` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.ListPlanChanges() -> *schematichq.ListPlanChangesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListPlanChangesRequest{
    Action: schematichq.PlanChangeActionAccessReinstated.Ptr(),
    BasePlanAction: schematichq.PlanChangeBasePlanActionFallback.Ptr(),
    CompanyID: schematichq.String(
        "company_id",
    ),
    CompanyIDs: []*string{
        schematichq.String(
            "company_ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.ListPlanChanges(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**action:** `*schematichq.PlanChangeAction` 
    
</dd>
</dl>

<dl>
<dd>

**basePlanAction:** `*schematichq.PlanChangeBasePlanAction` 
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetPlanChange(PlanChangeID) -> *schematichq.GetPlanChangeResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.GetPlanChange(
    context.TODO(),
    "plan_change_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planChangeID:** `string` — plan_change_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.ListPlanTraits() -> *schematichq.ListPlanTraitsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListPlanTraitsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    PlanID: schematichq.String(
        "plan_id",
    ),
    TraitID: schematichq.String(
        "trait_id",
    ),
    TraitIDs: []*string{
        schematichq.String(
            "trait_ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.ListPlanTraits(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetPlanTrait(PlanTraitID) -> *schematichq.GetPlanTraitResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.GetPlanTrait(
    context.TODO(),
    "plan_trait_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planTraitID:** `string` — plan_trait_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.UpdatePlanTraitsBulk(request) -> *schematichq.UpdatePlanTraitsBulkResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdatePlanTraitBulkRequestBody{
    ApplyToExistingCompanies: true,
    PlanID: "plan_id",
    Traits: []*schematichq.UpdatePlanTraitTraitRequestBody{
        &schematichq.UpdatePlanTraitTraitRequestBody{
            TraitID: "trait_id",
            TraitValue: "trait_value",
        },
    },
}
_, err := client.Companies.UpdatePlanTraitsBulk(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**applyToExistingCompanies:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**planID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**traits:** `[]*schematichq.UpdatePlanTraitTraitRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CountPlanTraits() -> *schematichq.CountPlanTraitsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountPlanTraitsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    PlanID: schematichq.String(
        "plan_id",
    ),
    TraitID: schematichq.String(
        "trait_id",
    ),
    TraitIDs: []*string{
        schematichq.String(
            "trait_ids",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.CountPlanTraits(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.UpsertUserTrait(request) -> *schematichq.UpsertUserTraitResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertTraitRequestBody{
    Keys: map[string]string{
        "key": "value",
    },
    Trait: "trait",
}
_, err := client.Companies.UpsertUserTrait(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.UpsertTraitRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.ListUsers() -> *schematichq.ListUsersResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListUsersRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    PlanID: schematichq.String(
        "plan_id",
    ),
    Q: schematichq.String(
        "q",
    ),
    SortOrderColumn: schematichq.String(
        "sort_order_column",
    ),
    SortOrderDirection: schematichq.SortDirectionAsc.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.ListUsers(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` — Filter users by company ID (starts with comp_)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` — Filter users by multiple user IDs (starts with user_)
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` — Filter users by plan ID (starts with plan_)
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for users by name, keys or string traits
    
</dd>
</dl>

<dl>
<dd>

**sortOrderColumn:** `*string` — Column to sort by (e.g. name, created_at, last_seen_at)
    
</dd>
</dl>

<dl>
<dd>

**sortOrderDirection:** `*schematichq.SortDirection` — Direction to sort by (asc or desc)
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.UpsertUser(request) -> *schematichq.UpsertUserResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertUserRequestBody{
    Keys: map[string]string{
        "key": "value",
    },
}
_, err := client.Companies.UpsertUser(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.UpsertUserRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.GetUser(UserID) -> *schematichq.GetUserResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.GetUser(
    context.TODO(),
    "user_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — user_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.DeleteUser(UserID) -> *schematichq.DeleteUserResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Companies.DeleteUser(
    context.TODO(),
    "user_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**userID:** `string` — user_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CountUsers() -> *schematichq.CountUsersResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountUsersRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    PlanID: schematichq.String(
        "plan_id",
    ),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Companies.CountUsers(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` — Filter users by company ID (starts with comp_)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` — Filter users by multiple user IDs (starts with user_)
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` — Filter users by plan ID (starts with plan_)
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for users by name, keys or string traits
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.CreateUser(request) -> *schematichq.CreateUserResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertUserRequestBody{
    Keys: map[string]string{
        "key": "value",
    },
}
_, err := client.Companies.CreateUser(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.UpsertUserRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.DeleteUserByKeys(request) -> *schematichq.DeleteUserByKeysResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.KeysRequestBody{
    Keys: map[string]string{
        "key": "value",
    },
}
_, err := client.Companies.DeleteUserByKeys(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.KeysRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Companies.LookupUser() -> *schematichq.LookupUserResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.LookupUserRequest{
    Keys: map[string]string{
        "keys": "keys",
    },
}
_, err := client.Companies.LookupUser(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**keys:** `map[string]string` — Key/value pairs
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## entitlements
<details><summary><code>client.Entitlements.ListCompanyOverrides() -> *schematichq.ListCompanyOverridesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompanyOverridesRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    CompanyIDs: []*string{
        schematichq.String(
            "company_ids",
        ),
    },
    FeatureID: schematichq.String(
        "feature_id",
    ),
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    WithoutExpired: schematichq.Bool(
        true,
    ),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.ListCompanyOverrides(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` — Filter company overrides by a single company ID (starting with comp_)
    
</dd>
</dl>

<dl>
<dd>

**companyIDs:** `*string` — Filter company overrides by multiple company IDs (starting with comp_)
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `*string` — Filter company overrides by a single feature ID (starting with feat_)
    
</dd>
</dl>

<dl>
<dd>

**featureIDs:** `*string` — Filter company overrides by multiple feature IDs (starting with feat_)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` — Filter company overrides by multiple company override IDs (starting with cmov_)
    
</dd>
</dl>

<dl>
<dd>

**withoutExpired:** `*bool` — Filter company overrides by whether they have not expired
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for company overrides by feature or company name
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CreateCompanyOverride(request) -> *schematichq.CreateCompanyOverrideResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateCompanyOverrideRequestBody{
    CompanyID: "company_id",
    FeatureID: "feature_id",
    ValueType: schematichq.EntitlementValueTypeBoolean,
}
_, err := client.Entitlements.CreateCompanyOverride(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**creditConsumptionRate:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**expirationDate:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriod:** `*schematichq.MetricPeriod` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriodMonthReset:** `*schematichq.MetricPeriodMonthReset` 
    
</dd>
</dl>

<dl>
<dd>

**modelRates:** `[]*schematichq.CreditModelRate` — Per-model rate overrides for inference features, keyed by provider and model. Each entry is a complete rate card: its consumption_rate and quantity_rates replace the entitlement's credit_consumption_rate and quantity_rates for events from that provider and model. An event matches an entry by exact model name first, then by its model name without a trailing snapshot date (claude-sonnet-4-5-20250929 matches claude-sonnet-4-5). Models with no entry burn at the entitlement's own rates. Omit to leave the overrides as they are; send null to clear them.
    
</dd>
</dl>

<dl>
<dd>

**note:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**quantityRates:** `map[string]float64` — Credits per unit of the quantity (per token for inference features), keyed by quantity key. Inference features may price input_tokens, output_tokens, cached_input_tokens, cache_creation_input_tokens and reasoning_tokens; reasoning_tokens is priced on top of output_tokens, so leave its rate at zero for providers that count reasoning inside output. Omit to leave the schedule as it is; send null to clear it.
    
</dd>
</dl>

<dl>
<dd>

**valueBool:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**valueCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueNumeric:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**valueTraitID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueType:** `schematichq.EntitlementValueType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.GetCompanyOverride(CompanyOverrideID) -> *schematichq.GetCompanyOverrideResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Entitlements.GetCompanyOverride(
    context.TODO(),
    "company_override_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyOverrideID:** `string` — company_override_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.UpdateCompanyOverride(CompanyOverrideID, request) -> *schematichq.UpdateCompanyOverrideResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCompanyOverrideRequestBody{
    ValueType: schematichq.EntitlementValueTypeBoolean,
}
_, err := client.Entitlements.UpdateCompanyOverride(
    context.TODO(),
    "company_override_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyOverrideID:** `string` — company_override_id
    
</dd>
</dl>

<dl>
<dd>

**creditConsumptionRate:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**expirationDate:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriod:** `*schematichq.MetricPeriod` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriodMonthReset:** `*schematichq.MetricPeriodMonthReset` 
    
</dd>
</dl>

<dl>
<dd>

**modelRates:** `[]*schematichq.CreditModelRate` — Per-model rate overrides for inference features, keyed by provider and model. Each entry is a complete rate card: its consumption_rate and quantity_rates replace the entitlement's credit_consumption_rate and quantity_rates for events from that provider and model. An event matches an entry by exact model name first, then by its model name without a trailing snapshot date (claude-sonnet-4-5-20250929 matches claude-sonnet-4-5). Models with no entry burn at the entitlement's own rates. Omit to leave the overrides as they are; send null to clear them.
    
</dd>
</dl>

<dl>
<dd>

**note:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**quantityRates:** `map[string]float64` — Credits per unit of the quantity (per token for inference features), keyed by quantity key. Inference features may price input_tokens, output_tokens, cached_input_tokens, cache_creation_input_tokens and reasoning_tokens; reasoning_tokens is priced on top of output_tokens, so leave its rate at zero for providers that count reasoning inside output. Omit to leave the schedule as it is; send null to clear it.
    
</dd>
</dl>

<dl>
<dd>

**valueBool:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**valueCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueNumeric:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**valueTraitID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueType:** `schematichq.EntitlementValueType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.DeleteCompanyOverride(CompanyOverrideID) -> *schematichq.DeleteCompanyOverrideResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Entitlements.DeleteCompanyOverride(
    context.TODO(),
    "company_override_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyOverrideID:** `string` — company_override_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CountCompanyOverrides() -> *schematichq.CountCompanyOverridesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCompanyOverridesRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    CompanyIDs: []*string{
        schematichq.String(
            "company_ids",
        ),
    },
    FeatureID: schematichq.String(
        "feature_id",
    ),
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    WithoutExpired: schematichq.Bool(
        true,
    ),
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.CountCompanyOverrides(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` — Filter company overrides by a single company ID (starting with comp_)
    
</dd>
</dl>

<dl>
<dd>

**companyIDs:** `*string` — Filter company overrides by multiple company IDs (starting with comp_)
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `*string` — Filter company overrides by a single feature ID (starting with feat_)
    
</dd>
</dl>

<dl>
<dd>

**featureIDs:** `*string` — Filter company overrides by multiple feature IDs (starting with feat_)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` — Filter company overrides by multiple company override IDs (starting with cmov_)
    
</dd>
</dl>

<dl>
<dd>

**withoutExpired:** `*bool` — Filter company overrides by whether they have not expired
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for company overrides by feature or company name
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.ListFeatureCompanies() -> *schematichq.ListFeatureCompaniesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListFeatureCompaniesRequest{
    FeatureID: "feature_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.ListFeatureCompanies(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CountFeatureCompanies() -> *schematichq.CountFeatureCompaniesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountFeatureCompaniesRequest{
    FeatureID: "feature_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.CountFeatureCompanies(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.ListFeatureUsage() -> *schematichq.ListFeatureUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListFeatureUsageRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    IncludeUsageAggregation: schematichq.Bool(
        true,
    ),
    ManagedBy: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    WithoutNegativeEntitlements: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.ListFeatureUsage(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyKeys:** `map[string]string` 
    
</dd>
</dl>

<dl>
<dd>

**featureIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**includeUsageAggregation:** `*bool` — Include time-bucketed usage aggregation (today, this week, this month, billing period) for credit-based entitlements. Defaults to false for performance.
    
</dd>
</dl>

<dl>
<dd>

**managedBy:** `*schematichq.BillingProviderType` — Filter for features managed by a billing provider, or by Schematic (no billing provider)
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**withoutNegativeEntitlements:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.ListFeatureUsageByChildren() -> *schematichq.ListFeatureUsageByChildrenResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListFeatureUsageByChildrenRequest{
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    ParentID: "parent_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.ListFeatureUsageByChildren(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**parentID:** `string` — The parent company whose children to list usage for (starts with comp_)
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for features by name
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CountFeatureUsageByChildren() -> *schematichq.CountFeatureUsageByChildrenResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountFeatureUsageByChildrenRequest{
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    ParentID: "parent_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.CountFeatureUsageByChildren(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**parentID:** `string` — The parent company whose children to list usage for (starts with comp_)
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for features by name
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.ListFeatureUsageHistory() -> *schematichq.ListFeatureUsageHistoryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListFeatureUsageHistoryRequest{
    CompanyIDs: []*string{
        schematichq.String(
            "company_ids",
        ),
    },
    EndTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    Granularity: schematichq.TimeSeriesGranularityDaily.Ptr(),
    StartTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.ListFeatureUsageHistory(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyIDs:** `*string` — Restrict to these company IDs; omit for every company in the environment
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `time.Time` — Exclusive end of the window; must fall on an hour boundary
    
</dd>
</dl>

<dl>
<dd>

**featureIDs:** `*string` — Restrict to these event features; omit for every event feature in the environment. Where several features measure the same event, each is reported separately and a page may carry more rows than the requested limit
    
</dd>
</dl>

<dl>
<dd>

**granularity:** `*schematichq.TimeSeriesGranularity` — Bucket the window; omit for a single total per company and feature
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `time.Time` — Inclusive start of the window; must fall on an hour boundary
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.GetFeatureUsageTimeSeries() -> *schematichq.GetFeatureUsageTimeSeriesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetFeatureUsageTimeSeriesRequest{
    CompanyID: "company_id",
    EndTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    FeatureID: "feature_id",
    Granularity: schematichq.TimeSeriesGranularityDaily.Ptr(),
    StartTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
}
_, err := client.Entitlements.GetFeatureUsageTimeSeries(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**granularity:** `*schematichq.TimeSeriesGranularity` 
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `time.Time` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CountFeatureUsage() -> *schematichq.CountFeatureUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountFeatureUsageRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    IncludeUsageAggregation: schematichq.Bool(
        true,
    ),
    ManagedBy: schematichq.BillingProviderTypeMetronome.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    WithoutNegativeEntitlements: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.CountFeatureUsage(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyKeys:** `map[string]string` 
    
</dd>
</dl>

<dl>
<dd>

**featureIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**includeUsageAggregation:** `*bool` — Include time-bucketed usage aggregation (today, this week, this month, billing period) for credit-based entitlements. Defaults to false for performance.
    
</dd>
</dl>

<dl>
<dd>

**managedBy:** `*schematichq.BillingProviderType` — Filter for features managed by a billing provider, or by Schematic (no billing provider)
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**withoutNegativeEntitlements:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.ListFeatureUsers() -> *schematichq.ListFeatureUsersResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListFeatureUsersRequest{
    FeatureID: "feature_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.ListFeatureUsers(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CountFeatureUsers() -> *schematichq.CountFeatureUsersResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountFeatureUsersRequest{
    FeatureID: "feature_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.CountFeatureUsers(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.ListPlanEntitlements() -> *schematichq.ListPlanEntitlementsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListPlanEntitlementsRequest{
    FeatureID: schematichq.String(
        "feature_id",
    ),
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    PlanID: schematichq.String(
        "plan_id",
    ),
    PlanIDs: []*string{
        schematichq.String(
            "plan_ids",
        ),
    },
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    PlanVersionIDs: []*string{
        schematichq.String(
            "plan_version_ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    WithMeteredProducts: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.ListPlanEntitlements(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `*string` — Filter plan entitlements by a single feature ID (starting with feat_)
    
</dd>
</dl>

<dl>
<dd>

**featureIDs:** `*string` — Filter plan entitlements by multiple feature IDs (starting with feat_)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` — Filter plan entitlements by multiple plan entitlement IDs (starting with pltl_)
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` — Filter plan entitlements by a single plan ID (starting with plan_)
    
</dd>
</dl>

<dl>
<dd>

**planIDs:** `*string` — Filter plan entitlements by multiple plan IDs (starting with plan_)
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter plan entitlements by a single plan version ID (starting with plvr_)
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDs:** `*string` — Filter plan entitlements by multiple plan version IDs (starting with plvr_)
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for plan entitlements by feature or company name
    
</dd>
</dl>

<dl>
<dd>

**withMeteredProducts:** `*bool` — Filter plan entitlements only with metered products
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CreatePlanEntitlement(request) -> *schematichq.CreatePlanEntitlementResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreatePlanEntitlementRequestBody{
    FeatureID: "feature_id",
    PlanID: "plan_id",
    ValueType: schematichq.EntitlementValueTypeBoolean,
}
_, err := client.Entitlements.CreatePlanEntitlement(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProductID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**billingThreshold:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**creditConsumptionRate:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**currencyPrices:** `[]*schematichq.CurrencyPriceRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriod:** `*schematichq.MetricPeriod` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriodMonthReset:** `*schematichq.MetricPeriodMonthReset` 
    
</dd>
</dl>

<dl>
<dd>

**modelRates:** `[]*schematichq.CreditModelRate` — Per-model rate overrides for inference features, keyed by provider and model. Each entry is a complete rate card: its consumption_rate and quantity_rates replace the entitlement's credit_consumption_rate and quantity_rates for events from that provider and model. An event matches an entry by exact model name first, then by its model name without a trailing snapshot date (claude-sonnet-4-5-20250929 matches claude-sonnet-4-5). Models with no entry burn at the entitlement's own rates. Omit to leave the overrides as they are; send null to clear them.
    
</dd>
</dl>

<dl>
<dd>

**monthlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**overageBillingCadence:** `*schematichq.BillingArrearsCadence` — How often overage charges are assessed and invoiced. Defaults to end_of_billing_period, where the billing provider aggregates usage over the subscription's own period and bills it at period end. A monthly allowance on a plan with a quarterly or yearly price is billed monthly instead, because the provider would apply one allowance to the whole period; an allowance that resets daily or weekly is refused when Stripe bills the overage. Set to monthly or quarterly to have overage assessed each month or quarter and billed on its own invoice, so an annual plan bills overage before renewal. A quarter charges each month's usage against that month's allowance. Only applies to overage price behavior.
    
</dd>
</dl>

<dl>
<dd>

**overageBillingProductID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**overageInvoiceAnchor:** `*schematichq.BillingArrearsAnchor` — Which boundary closes a monthly or quarterly overage window: the subscription's own recurrence (billing_period_start) or the calendar month (month_end). Quarterly windows run in three-month blocks from the billing period start, held to the subscription's own period, or in calendar quarters at month_end. Only applies when overage_billing_cadence is monthly or quarterly, and must match metric_period_month_reset so each window closes when the allowance resets: billing_period_start for billing_cycle, month_end for first_of_month. Defaults to the anchor that matches the reset.
    
</dd>
</dl>

<dl>
<dd>

**planID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**priceBehavior:** `*schematichq.EntitlementPriceBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**priceTiers:** `[]*schematichq.CreatePriceTierRequestBody` — Use MonthlyPriceTiers or YearlyPriceTiers instead
    
</dd>
</dl>

<dl>
<dd>

**quantityRates:** `map[string]float64` — Credits per unit of the quantity (per token for inference features), keyed by quantity key. Inference features may price input_tokens, output_tokens, cached_input_tokens, cache_creation_input_tokens and reasoning_tokens; reasoning_tokens is priced on top of output_tokens, so leave its rate at zero for providers that count reasoning inside output. Omit to leave the schedule as it is; send null to clear it.
    
</dd>
</dl>

<dl>
<dd>

**quarterlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**softLimit:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**tierMode:** `*schematichq.BillingTiersMode` 
    
</dd>
</dl>

<dl>
<dd>

**usageQuantity:** `*int64` — The committed unit quantity for this entitlement. For custom plans this is the minimum the company is contractually committed to: the company can buy more, and finalizing a new plan version sets the subscription quantity to the larger of this value and what the subscription already holds. For standard plans it is the quantity pre-filled when subscribing. Only applies to pay-in-advance entitlements.
    
</dd>
</dl>

<dl>
<dd>

**valueBool:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**valueCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueNumeric:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**valueTraitID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueType:** `schematichq.EntitlementValueType` 
    
</dd>
</dl>

<dl>
<dd>

**warningTiers:** `[]*schematichq.WarningTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.GetPlanEntitlement(PlanEntitlementID) -> *schematichq.GetPlanEntitlementResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Entitlements.GetPlanEntitlement(
    context.TODO(),
    "plan_entitlement_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planEntitlementID:** `string` — plan_entitlement_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.UpdatePlanEntitlement(PlanEntitlementID, request) -> *schematichq.UpdatePlanEntitlementResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdatePlanEntitlementRequestBody{
    ValueType: schematichq.EntitlementValueTypeBoolean,
}
_, err := client.Entitlements.UpdatePlanEntitlement(
    context.TODO(),
    "plan_entitlement_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planEntitlementID:** `string` — plan_entitlement_id
    
</dd>
</dl>

<dl>
<dd>

**billingProductID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**billingThreshold:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**creditConsumptionRate:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**currencyPrices:** `[]*schematichq.CurrencyPriceRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriod:** `*schematichq.MetricPeriod` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriodMonthReset:** `*schematichq.MetricPeriodMonthReset` 
    
</dd>
</dl>

<dl>
<dd>

**modelRates:** `[]*schematichq.CreditModelRate` — Per-model rate overrides for inference features, keyed by provider and model. Each entry is a complete rate card: its consumption_rate and quantity_rates replace the entitlement's credit_consumption_rate and quantity_rates for events from that provider and model. An event matches an entry by exact model name first, then by its model name without a trailing snapshot date (claude-sonnet-4-5-20250929 matches claude-sonnet-4-5). Models with no entry burn at the entitlement's own rates. Omit to leave the overrides as they are; send null to clear them.
    
</dd>
</dl>

<dl>
<dd>

**monthlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**overageBillingCadence:** `*schematichq.BillingArrearsCadence` — How often overage charges are assessed and invoiced. Defaults to end_of_billing_period, where the billing provider aggregates usage over the subscription's own period and bills it at period end. A monthly allowance on a plan with a quarterly or yearly price is billed monthly instead, because the provider would apply one allowance to the whole period; an allowance that resets daily or weekly is refused when Stripe bills the overage. Set to monthly or quarterly to have overage assessed each month or quarter and billed on its own invoice, so an annual plan bills overage before renewal. A quarter charges each month's usage against that month's allowance. Only applies to overage price behavior.
    
</dd>
</dl>

<dl>
<dd>

**overageBillingProductID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**overageInvoiceAnchor:** `*schematichq.BillingArrearsAnchor` — Which boundary closes a monthly or quarterly overage window: the subscription's own recurrence (billing_period_start) or the calendar month (month_end). Quarterly windows run in three-month blocks from the billing period start, held to the subscription's own period, or in calendar quarters at month_end. Only applies when overage_billing_cadence is monthly or quarterly, and must match metric_period_month_reset so each window closes when the allowance resets: billing_period_start for billing_cycle, month_end for first_of_month. Defaults to the anchor that matches the reset.
    
</dd>
</dl>

<dl>
<dd>

**priceBehavior:** `*schematichq.EntitlementPriceBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**priceTiers:** `[]*schematichq.CreatePriceTierRequestBody` — Use MonthlyPriceTiers or YearlyPriceTiers instead
    
</dd>
</dl>

<dl>
<dd>

**quantityRates:** `map[string]float64` — Credits per unit of the quantity (per token for inference features), keyed by quantity key. Inference features may price input_tokens, output_tokens, cached_input_tokens, cache_creation_input_tokens and reasoning_tokens; reasoning_tokens is priced on top of output_tokens, so leave its rate at zero for providers that count reasoning inside output. Omit to leave the schedule as it is; send null to clear it.
    
</dd>
</dl>

<dl>
<dd>

**quarterlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**softLimit:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**tierMode:** `*schematichq.BillingTiersMode` 
    
</dd>
</dl>

<dl>
<dd>

**usageQuantity:** `*int64` — The committed unit quantity for this entitlement. For custom plans this is the minimum the company is contractually committed to: the company can buy more, and finalizing a new plan version sets the subscription quantity to the larger of this value and what the subscription already holds. For standard plans it is the quantity pre-filled when subscribing. Only applies to pay-in-advance entitlements.
    
</dd>
</dl>

<dl>
<dd>

**valueBool:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**valueCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueNumeric:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**valueTraitID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueType:** `schematichq.EntitlementValueType` 
    
</dd>
</dl>

<dl>
<dd>

**warningTiers:** `[]*schematichq.WarningTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.DeletePlanEntitlement(PlanEntitlementID) -> *schematichq.DeletePlanEntitlementResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Entitlements.DeletePlanEntitlement(
    context.TODO(),
    "plan_entitlement_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planEntitlementID:** `string` — plan_entitlement_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.UpsertPlanEntitlementForBillingProduct(request) -> *schematichq.UpsertPlanEntitlementForBillingProductResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingLinkedPlanEntitlementRequestBody{
    BillingProvider: schematichq.BillingProviderTypeMetronome,
    ExternalResourceID: "external_resource_id",
    FeatureID: "feature_id",
    PlanID: "plan_id",
    ValueType: schematichq.EntitlementValueTypeBoolean,
}
_, err := client.Entitlements.UpsertPlanEntitlementForBillingProduct(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProductID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**billingProvider:** `schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**billingThreshold:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**creditConsumptionRate:** `*float64` 
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` 
    
</dd>
</dl>

<dl>
<dd>

**currencyPrices:** `[]*schematichq.CurrencyPriceRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**externalResourceID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriod:** `*schematichq.MetricPeriod` 
    
</dd>
</dl>

<dl>
<dd>

**metricPeriodMonthReset:** `*schematichq.MetricPeriodMonthReset` 
    
</dd>
</dl>

<dl>
<dd>

**modelRates:** `[]*schematichq.CreditModelRate` — Per-model rate overrides for inference features, keyed by provider and model. Each entry is a complete rate card: its consumption_rate and quantity_rates replace the entitlement's credit_consumption_rate and quantity_rates for events from that provider and model. An event matches an entry by exact model name first, then by its model name without a trailing snapshot date (claude-sonnet-4-5-20250929 matches claude-sonnet-4-5). Models with no entry burn at the entitlement's own rates. Omit to leave the overrides as they are; send null to clear them.
    
</dd>
</dl>

<dl>
<dd>

**monthlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**monthlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**overageBillingCadence:** `*schematichq.BillingArrearsCadence` — How often overage charges are assessed and invoiced. Defaults to end_of_billing_period, where the billing provider aggregates usage over the subscription's own period and bills it at period end. A monthly allowance on a plan with a quarterly or yearly price is billed monthly instead, because the provider would apply one allowance to the whole period; an allowance that resets daily or weekly is refused when Stripe bills the overage. Set to monthly or quarterly to have overage assessed each month or quarter and billed on its own invoice, so an annual plan bills overage before renewal. A quarter charges each month's usage against that month's allowance. Only applies to overage price behavior.
    
</dd>
</dl>

<dl>
<dd>

**overageBillingProductID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**overageInvoiceAnchor:** `*schematichq.BillingArrearsAnchor` — Which boundary closes a monthly or quarterly overage window: the subscription's own recurrence (billing_period_start) or the calendar month (month_end). Quarterly windows run in three-month blocks from the billing period start, held to the subscription's own period, or in calendar quarters at month_end. Only applies when overage_billing_cadence is monthly or quarterly, and must match metric_period_month_reset so each window closes when the allowance resets: billing_period_start for billing_cycle, month_end for first_of_month. Defaults to the anchor that matches the reset.
    
</dd>
</dl>

<dl>
<dd>

**planID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**priceBehavior:** `*schematichq.EntitlementPriceBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**priceTiers:** `[]*schematichq.CreatePriceTierRequestBody` — Use MonthlyPriceTiers or YearlyPriceTiers instead
    
</dd>
</dl>

<dl>
<dd>

**quantityRates:** `map[string]float64` — Credits per unit of the quantity (per token for inference features), keyed by quantity key. Inference features may price input_tokens, output_tokens, cached_input_tokens, cache_creation_input_tokens and reasoning_tokens; reasoning_tokens is priced on top of output_tokens, so leave its rate at zero for providers that count reasoning inside output. Omit to leave the schedule as it is; send null to clear it.
    
</dd>
</dl>

<dl>
<dd>

**quarterlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**quarterlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**softLimit:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**tierMode:** `*schematichq.BillingTiersMode` 
    
</dd>
</dl>

<dl>
<dd>

**usageQuantity:** `*int64` — The committed unit quantity for this entitlement. For custom plans this is the minimum the company is contractually committed to: the company can buy more, and finalizing a new plan version sets the subscription quantity to the larger of this value and what the subscription already holds. For standard plans it is the quantity pre-filled when subscribing. Only applies to pay-in-advance entitlements.
    
</dd>
</dl>

<dl>
<dd>

**valueBool:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**valueCreditID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueNumeric:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**valueTraitID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**valueType:** `schematichq.EntitlementValueType` 
    
</dd>
</dl>

<dl>
<dd>

**warningTiers:** `[]*schematichq.WarningTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyMeteredPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyPriceTiers:** `[]*schematichq.CreatePriceTierRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyUnitPrice:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**yearlyUnitPriceDecimal:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CountPlanEntitlements() -> *schematichq.CountPlanEntitlementsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountPlanEntitlementsRequest{
    FeatureID: schematichq.String(
        "feature_id",
    ),
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    PlanID: schematichq.String(
        "plan_id",
    ),
    PlanIDs: []*string{
        schematichq.String(
            "plan_ids",
        ),
    },
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    PlanVersionIDs: []*string{
        schematichq.String(
            "plan_version_ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    WithMeteredProducts: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Entitlements.CountPlanEntitlements(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `*string` — Filter plan entitlements by a single feature ID (starting with feat_)
    
</dd>
</dl>

<dl>
<dd>

**featureIDs:** `*string` — Filter plan entitlements by multiple feature IDs (starting with feat_)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` — Filter plan entitlements by multiple plan entitlement IDs (starting with pltl_)
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` — Filter plan entitlements by a single plan ID (starting with plan_)
    
</dd>
</dl>

<dl>
<dd>

**planIDs:** `*string` — Filter plan entitlements by multiple plan IDs (starting with plan_)
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter plan entitlements by a single plan version ID (starting with plvr_)
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDs:** `*string` — Filter plan entitlements by multiple plan version IDs (starting with plvr_)
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for plan entitlements by feature or company name
    
</dd>
</dl>

<dl>
<dd>

**withMeteredProducts:** `*bool` — Filter plan entitlements only with metered products
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.DuplicatePlanEntitlements(request) -> *schematichq.DuplicatePlanEntitlementsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.DuplicatePlanEntitlementsRequestBody{
    SourcePlanID: "source_plan_id",
    TargetPlanID: "target_plan_id",
}
_, err := client.Entitlements.DuplicatePlanEntitlements(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**sourcePlanID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**targetPlanID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.GetFeatureUsageByCompany() -> *schematichq.GetFeatureUsageByCompanyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetFeatureUsageByCompanyRequest{
    Keys: map[string]string{
        "keys": "keys",
    },
}
_, err := client.Entitlements.GetFeatureUsageByCompany(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**keys:** `map[string]string` — Key/value pairs
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.GetUserUsageByCompany() -> *schematichq.GetUserUsageByCompanyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetUserUsageByCompanyRequest{
    CompanyID: "company_id",
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    FeatureID: schematichq.String(
        "feature_id",
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
}
_, err := client.Entitlements.GetUserUsageByCompany(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — Company to break usage down for
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` — End of the usage window (exclusive); defaults to now
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `*string` — Restrict to a single event-based feature
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` — Start of the usage window; defaults to 30 days before the end
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.GetCompanyUserUsageMetrics() -> *schematichq.GetCompanyUserUsageMetricsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetCompanyUserUsageMetricsRequest{
    CompanyID: "company_id",
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
}
_, err := client.Entitlements.GetCompanyUserUsageMetrics(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — Company to list available metrics for
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` — End of the usage window (exclusive); defaults to now
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` — Start of the usage window; defaults to 30 days before the end
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.ListCompanyUserUsage() -> *schematichq.ListCompanyUserUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompanyUserUsageRequest{
    CompanyID: "company_id",
    Currency: schematichq.CurrencyAed.Ptr(),
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    FeatureID: schematichq.String(
        "feature_id",
    ),
    Metric: schematichq.UserUsageMetricCost,
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
}
_, err := client.Entitlements.ListCompanyUserUsage(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — Company to break usage down for
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` — Currency to report cost in when metric is cost; defaults to the currency most of the company's priced model calls are in
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` — End of the usage window (exclusive); defaults to now
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `*string` — The event-based feature to break down; required when metric is feature
    
</dd>
</dl>

<dl>
<dd>

**metric:** `schematichq.UserUsageMetric` — Which metric to break usage down by
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` — Start of the usage window; defaults to 30 days before the end
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.CountCompanyUserUsage() -> *schematichq.CountCompanyUserUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCompanyUserUsageRequest{
    CompanyID: "company_id",
    Currency: schematichq.CurrencyAed.Ptr(),
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    FeatureID: schematichq.String(
        "feature_id",
    ),
    Metric: schematichq.UserUsageMetricCost,
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
}
_, err := client.Entitlements.CountCompanyUserUsage(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — Company to break usage down for
    
</dd>
</dl>

<dl>
<dd>

**currency:** `*schematichq.Currency` — Currency to report cost in when metric is cost; defaults to the currency most of the company's priced model calls are in
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` — End of the usage window (exclusive); defaults to now
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `*string` — The event-based feature to break down; required when metric is feature
    
</dd>
</dl>

<dl>
<dd>

**metric:** `schematichq.UserUsageMetric` — Which metric to break usage down by
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` — Start of the usage window; defaults to 30 days before the end
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Entitlements.GetUserUsageDetail() -> *schematichq.GetUserUsageDetailResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetUserUsageDetailRequest{
    CompanyID: "company_id",
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    UserID: "user_id",
}
_, err := client.Entitlements.GetUserUsageDetail(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — Company the user belongs to
    
</dd>
</dl>

<dl>
<dd>

**endTime:** `*time.Time` — End of the usage window (exclusive); defaults to now
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` — Start of the usage window; defaults to 30 days before the end
    
</dd>
</dl>

<dl>
<dd>

**userID:** `string` — User to break usage down for
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## plans
<details><summary><code>client.Plans.UpdateCompanyPlans(CompanyID, request) -> *schematichq.UpdateCompanyPlansResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateCompanyPlansRequestBody{
    AddOnIDs: []string{
        "add_on_ids",
    },
}
_, err := client.Plans.UpdateCompanyPlans(
    context.TODO(),
    "company_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` — company_id
    
</dd>
</dl>

<dl>
<dd>

**addOnIDs:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**basePlanID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.ListCustomPlanBillings() -> *schematichq.ListCustomPlanBillingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCustomPlanBillingsRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    PlanID: schematichq.String(
        "plan_id",
    ),
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    PlanBillingSource: schematichq.PlanBillingSourceAmendment.Ptr(),
    PlanBillingSources: []*schematichq.PlanBillingSource{
        schematichq.PlanBillingSourceAmendment.Ptr(),
    },
    Status: schematichq.CustomPlanBillingStatusActive.Ptr(),
    Statuses: []*schematichq.CustomPlanBillingStatus{
        schematichq.CustomPlanBillingStatusActive.Ptr(),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Plans.ListCustomPlanBillings(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` — Filter by company ID
    
</dd>
</dl>

<dl>
<dd>

**planID:** `*string` — Filter by plan ID
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter by the plan version the billing record was created for
    
</dd>
</dl>

<dl>
<dd>

**planBillingSource:** `*schematichq.PlanBillingSource` — Filter by the flow that created the billing record: custom_plan for a first publish, amendment for a republish, manage_plan for a standard plan assigned by invoice. Defaults to custom_plan unless plan_billing_sources is set.
    
</dd>
</dl>

<dl>
<dd>

**planBillingSources:** `*schematichq.PlanBillingSource` — Filter by multiple billing sources. Takes precedence over plan_billing_source.
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.CustomPlanBillingStatus` — Filter by billing status
    
</dd>
</dl>

<dl>
<dd>

**statuses:** `*schematichq.CustomPlanBillingStatus` — Filter by multiple billing statuses
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.CancelScheduledCustomPlanBilling(CustomPlanBillingID, request) -> *schematichq.CancelScheduledCustomPlanBillingResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := map[string]any{
    "key": "value",
}
_, err := client.Plans.CancelScheduledCustomPlanBilling(
    context.TODO(),
    "custom_plan_billing_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**customPlanBillingID:** `string` — custom_plan_billing_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `schematichq.CancelCustomPlanBillingRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.MarkCustomPlanBillingPaid(CustomPlanBillingID, request) -> *schematichq.MarkCustomPlanBillingPaidResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := map[string]any{
    "key": "value",
}
_, err := client.Plans.MarkCustomPlanBillingPaid(
    context.TODO(),
    "custom_plan_billing_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**customPlanBillingID:** `string` — custom_plan_billing_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `schematichq.MarkCustomPlanBillingPaidRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.RetryCustomPlanBilling(CustomPlanBillingID, request) -> *schematichq.RetryCustomPlanBillingResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.RetryCustomPlanBillingRequestBody{
    CustomerEmail: "customer_email",
}
_, err := client.Plans.RetryCustomPlanBilling(
    context.TODO(),
    "custom_plan_billing_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**customPlanBillingID:** `string` — custom_plan_billing_id
    
</dd>
</dl>

<dl>
<dd>

**activationStrategy:** `*schematichq.CustomPlanActivationStrategy` 
    
</dd>
</dl>

<dl>
<dd>

**billingCycleAnchor:** `*time.Time` — The date the subscription's billing period renews on. Only honored when the retry creates a subscription.
    
</dd>
</dl>

<dl>
<dd>

**billingStartDate:** `*time.Time` — The date the contract term starts. A past date backdates the subscription so the first invoice covers the term from this date to the renewal date. Requires billing_cycle_anchor. When both are omitted, the term pinned at finalize is reissued. Only honored when the retry creates a subscription.
    
</dd>
</dl>

<dl>
<dd>

**customerEmail:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**daysUntilDue:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**endDate:** `*time.Time` — When a plan that doesn't renew ends. Moved back to the last renewal on or before it. When omitted, the end date set at finalize is reissued. Only honored when the retry creates a subscription.
    
</dd>
</dl>

<dl>
<dd>

**prorateFirstPeriod:** `*bool` — When true, the partial period between the subscription starting and its renewal date is billed pro rata straight away. When false that period is free and no invoice is raised until the renewal date. Only applies alongside billing_cycle_anchor. Defaults to true.
    
</dd>
</dl>

<dl>
<dd>

**sendInvoice:** `*bool` — Whether Stripe emails the invoice when it is finalized. Defaults to true.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.CreateCustomPlan(request) -> *schematichq.CreateCustomPlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateCustomPlanRequestBody{
    CompanyID: "company_id",
    Name: "name",
}
_, err := client.Plans.CreateCustomPlan(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProvider:** `*schematichq.BillingProviderType` — Who bills the plan: stripe or schematic. Schematic needs Schematic Billing on, and Stripe needs a Stripe connection that bills. Omit it to bill through the environment's default provider.
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**copiedFromPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**copiedPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*schematichq.PlanIcon` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.ListPlans() -> *schematichq.ListPlansResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListPlansRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    CompanyScopedOnly: schematichq.Bool(
        true,
    ),
    ExcludeCompanyScoped: schematichq.Bool(
        true,
    ),
    ExcludeUnused: schematichq.Bool(
        true,
    ),
    ForFallbackPlan: schematichq.Bool(
        true,
    ),
    ForInitialPlan: schematichq.Bool(
        true,
    ),
    ForTrialExpiryPlan: schematichq.Bool(
        true,
    ),
    HasProductID: schematichq.Bool(
        true,
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    IncludeDraftVersions: schematichq.Bool(
        true,
    ),
    PlanType: schematichq.PlanTypePlan.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    ScopedToCompanyID: schematichq.String(
        "scoped_to_company_id",
    ),
    WithEntitlements: schematichq.Bool(
        true,
    ),
    WithPublishedVersion: schematichq.Bool(
        true,
    ),
    WithoutEntitlementForIncludeDrafts: schematichq.Bool(
        true,
    ),
    WithoutEntitlementFor: schematichq.String(
        "without_entitlement_for",
    ),
    WithoutPaidProductID: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Plans.ListPlans(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyScopedOnly:** `*bool` — Only return plans that are scoped to a company (custom plans assigned to a company)
    
</dd>
</dl>

<dl>
<dd>

**excludeCompanyScoped:** `*bool` — Exclude plans that are scoped to a company (custom plans assigned to a company)
    
</dd>
</dl>

<dl>
<dd>

**excludeUnused:** `*bool` — Exclude plans that nothing is using: no company is on the plan and it has no draft version
    
</dd>
</dl>

<dl>
<dd>

**forFallbackPlan:** `*bool` — Filter for plans valid as fallback plans (not linked to billing)
    
</dd>
</dl>

<dl>
<dd>

**forInitialPlan:** `*bool` — Filter for plans valid as initial plans (not linked to billing, free, or auto-cancelling trial)
    
</dd>
</dl>

<dl>
<dd>

**forTrialExpiryPlan:** `*bool` — Filter for plans valid as trial expiry plans (not linked to billing or free)
    
</dd>
</dl>

<dl>
<dd>

**hasProductID:** `*bool` — Filter out plans that do not have a billing product ID
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**includeDraftVersions:** `*bool` — Include billing settings from draft versions for plans which have draft version
    
</dd>
</dl>

<dl>
<dd>

**planType:** `*schematichq.PlanType` — Filter by plan type
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**scopedToCompanyID:** `*string` — Filter plans scoped to a specific company (custom plans)
    
</dd>
</dl>

<dl>
<dd>

**withEntitlements:** `*bool` — Include each plan's entitlements in the response
    
</dd>
</dl>

<dl>
<dd>

**withPublishedVersion:** `*bool` — Only return plans that have a published version
    
</dd>
</dl>

<dl>
<dd>

**withoutEntitlementForIncludeDrafts:** `*bool` — With without_entitlement_for, also treat an entitlement on a plan's draft version as existing
    
</dd>
</dl>

<dl>
<dd>

**withoutEntitlementFor:** `*string` — Filter out plans that already have a plan entitlement for the specified feature ID
    
</dd>
</dl>

<dl>
<dd>

**withoutPaidProductID:** `*bool` — Filter out plans that have a paid billing product ID
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.CreatePlan(request) -> *schematichq.CreatePlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreatePlanRequestBody{
    Name: "name",
    PlanType: schematichq.PlanTypePlan,
}
_, err := client.Plans.CreatePlan(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.CreatePlanRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.GetPlan(PlanID) -> *schematichq.GetPlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetPlanRequest{
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
}
_, err := client.Plans.GetPlan(
    context.TODO(),
    "plan_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Fetch billing settings for a specific plan version
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.UpdatePlan(PlanID, request) -> *schematichq.UpdatePlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdatePlanRequestBody{
    Name: "name",
}
_, err := client.Plans.UpdatePlan(
    context.TODO(),
    "plan_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.UpdatePlanRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.DeletePlan(PlanID) -> *schematichq.DeletePlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Plans.DeletePlan(
    context.TODO(),
    "plan_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.UpsertBillingProductPlan(PlanID, request) -> *schematichq.UpsertBillingProductPlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertBillingProductRequestBody{
    ChargeType: schematichq.ChargeTypeFree,
    IsTrialable: true,
}
_, err := client.Plans.UpsertBillingProductPlan(
    context.TODO(),
    "plan_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.UpsertBillingProductRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.UpsertPlanForBillingProduct(request) -> *schematichq.UpsertPlanForBillingProductResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingLinkedPlanRequestBody{
    BillingProvider: schematichq.BillingProviderTypeMetronome,
    ExternalResourceID: "external_resource_id",
    Name: "name",
    PlanType: schematichq.PlanTypePlan,
}
_, err := client.Plans.UpsertPlanForBillingProduct(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProvider:** `schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**externalResourceID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**externalResourceVersion:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*schematichq.PlanIcon` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**planType:** `schematichq.PlanType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.ListBillingProductMatchCompanies() -> *schematichq.ListBillingProductMatchCompaniesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListBillingProductMatchCompaniesRequest{
    PlanID: "plan_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Plans.ListBillingProductMatchCompanies(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — The plan ID to find billing product match companies for
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for companies by name, keys or string traits
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.CountBillingProductMatchCompanies() -> *schematichq.CountBillingProductMatchCompaniesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountBillingProductMatchCompaniesRequest{
    PlanID: "plan_id",
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Plans.CountBillingProductMatchCompanies(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — The plan ID to find billing product match companies for
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search for companies by name, keys or string traits
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.CountPlans() -> *schematichq.CountPlansResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountPlansRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    CompanyScopedOnly: schematichq.Bool(
        true,
    ),
    ExcludeCompanyScoped: schematichq.Bool(
        true,
    ),
    ExcludeUnused: schematichq.Bool(
        true,
    ),
    ForFallbackPlan: schematichq.Bool(
        true,
    ),
    ForInitialPlan: schematichq.Bool(
        true,
    ),
    ForTrialExpiryPlan: schematichq.Bool(
        true,
    ),
    HasProductID: schematichq.Bool(
        true,
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    IncludeDraftVersions: schematichq.Bool(
        true,
    ),
    PlanType: schematichq.PlanTypePlan.Ptr(),
    Q: schematichq.String(
        "q",
    ),
    ScopedToCompanyID: schematichq.String(
        "scoped_to_company_id",
    ),
    WithEntitlements: schematichq.Bool(
        true,
    ),
    WithPublishedVersion: schematichq.Bool(
        true,
    ),
    WithoutEntitlementForIncludeDrafts: schematichq.Bool(
        true,
    ),
    WithoutEntitlementFor: schematichq.String(
        "without_entitlement_for",
    ),
    WithoutPaidProductID: schematichq.Bool(
        true,
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Plans.CountPlans(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyScopedOnly:** `*bool` — Only return plans that are scoped to a company (custom plans assigned to a company)
    
</dd>
</dl>

<dl>
<dd>

**excludeCompanyScoped:** `*bool` — Exclude plans that are scoped to a company (custom plans assigned to a company)
    
</dd>
</dl>

<dl>
<dd>

**excludeUnused:** `*bool` — Exclude plans that nothing is using: no company is on the plan and it has no draft version
    
</dd>
</dl>

<dl>
<dd>

**forFallbackPlan:** `*bool` — Filter for plans valid as fallback plans (not linked to billing)
    
</dd>
</dl>

<dl>
<dd>

**forInitialPlan:** `*bool` — Filter for plans valid as initial plans (not linked to billing, free, or auto-cancelling trial)
    
</dd>
</dl>

<dl>
<dd>

**forTrialExpiryPlan:** `*bool` — Filter for plans valid as trial expiry plans (not linked to billing or free)
    
</dd>
</dl>

<dl>
<dd>

**hasProductID:** `*bool` — Filter out plans that do not have a billing product ID
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**includeDraftVersions:** `*bool` — Include billing settings from draft versions for plans which have draft version
    
</dd>
</dl>

<dl>
<dd>

**planType:** `*schematichq.PlanType` — Filter by plan type
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**scopedToCompanyID:** `*string` — Filter plans scoped to a specific company (custom plans)
    
</dd>
</dl>

<dl>
<dd>

**withEntitlements:** `*bool` — Include each plan's entitlements in the response
    
</dd>
</dl>

<dl>
<dd>

**withPublishedVersion:** `*bool` — Only return plans that have a published version
    
</dd>
</dl>

<dl>
<dd>

**withoutEntitlementForIncludeDrafts:** `*bool` — With without_entitlement_for, also treat an entitlement on a plan's draft version as existing
    
</dd>
</dl>

<dl>
<dd>

**withoutEntitlementFor:** `*string` — Filter out plans that already have a plan entitlement for the specified feature ID
    
</dd>
</dl>

<dl>
<dd>

**withoutPaidProductID:** `*bool` — Filter out plans that have a paid billing product ID
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.ListPlanIssues() -> *schematichq.ListPlanIssuesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListPlanIssuesRequest{
    PlanID: "plan_id",
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
}
_, err := client.Plans.ListPlanIssues(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.DeletePlanVersion(PlanVersionID) -> *schematichq.DeletePlanVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.DeletePlanVersionRequest{
    PromoteArchivedVersion: schematichq.Bool(
        true,
    ),
}
_, err := client.Plans.DeletePlanVersion(
    context.TODO(),
    "plan_version_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionID:** `string` — plan_version_id
    
</dd>
</dl>

<dl>
<dd>

**promoteArchivedVersion:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.GetPlanVersionDiff(PlanVersionID) -> *schematichq.GetPlanVersionDiffResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetPlanVersionDiffRequest{
    Against: schematichq.String(
        "against",
    ),
}
_, err := client.Plans.GetPlanVersionDiff(
    context.TODO(),
    "plan_version_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionID:** `string` — plan_version_id
    
</dd>
</dl>

<dl>
<dd>

**against:** `*string` — The version to compare against. Defaults to the plan's published version.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.PreviewNativePublish(PlanVersionID, request) -> *schematichq.PreviewNativePublishResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.PublishPlanVersionRequestBody{
    ExcludedCompanyIDs: []string{
        "excluded_company_ids",
    },
    MigrationStrategy: schematichq.PlanVersionMigrationStrategyEndOfBillingPeriod,
}
_, err := client.Plans.PreviewNativePublish(
    context.TODO(),
    "plan_version_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionID:** `string` — plan_version_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.PublishPlanVersionRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.PublishPlanVersion(PlanVersionID, request) -> *schematichq.PublishPlanVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.PublishPlanVersionRequestBody{
    ExcludedCompanyIDs: []string{
        "excluded_company_ids",
    },
    MigrationStrategy: schematichq.PlanVersionMigrationStrategyEndOfBillingPeriod,
}
_, err := client.Plans.PublishPlanVersion(
    context.TODO(),
    "plan_version_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionID:** `string` — plan_version_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.PublishPlanVersionRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plans.PreviewPublishPlanVersion(PlanVersionID, request) -> *schematichq.PreviewPublishPlanVersionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.PublishPlanVersionRequestBody{
    ExcludedCompanyIDs: []string{
        "excluded_company_ids",
    },
    MigrationStrategy: schematichq.PlanVersionMigrationStrategyEndOfBillingPeriod,
}
_, err := client.Plans.PreviewPublishPlanVersion(
    context.TODO(),
    "plan_version_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionID:** `string` — plan_version_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.PublishPlanVersionRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## components
<details><summary><code>client.Components.ListComponents() -> *schematichq.ListComponentsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListComponentsRequest{
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Components.ListComponents(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Components.CreateComponent(request) -> *schematichq.CreateComponentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateComponentRequestBody{
    EntityType: schematichq.ComponentEntityTypeBilling,
    Name: "name",
}
_, err := client.Components.CreateComponent(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ast:** `map[string]float64` 
    
</dd>
</dl>

<dl>
<dd>

**entityType:** `schematichq.ComponentEntityType` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Components.GetComponent(ComponentID) -> *schematichq.GetComponentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Components.GetComponent(
    context.TODO(),
    "component_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**componentID:** `string` — component_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Components.UpdateComponent(ComponentID, request) -> *schematichq.UpdateComponentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateComponentRequestBody{}
_, err := client.Components.UpdateComponent(
    context.TODO(),
    "component_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**componentID:** `string` — component_id
    
</dd>
</dl>

<dl>
<dd>

**ast:** `map[string]float64` 
    
</dd>
</dl>

<dl>
<dd>

**entityType:** `*schematichq.ComponentEntityType` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**state:** `*schematichq.ComponentState` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Components.DeleteComponent(ComponentID) -> *schematichq.DeleteComponentResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Components.DeleteComponent(
    context.TODO(),
    "component_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**componentID:** `string` — component_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Components.BindCatalog(ComponentID, request) -> *schematichq.BindCatalogResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.BindCatalogRequestBody{}
_, err := client.Components.BindCatalog(
    context.TODO(),
    "component_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**componentID:** `string` — component_id
    
</dd>
</dl>

<dl>
<dd>

**catalogID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Components.CountComponents() -> *schematichq.CountComponentsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountComponentsRequest{
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Components.CountComponents(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Components.PreviewComponentData() -> *schematichq.PreviewComponentDataResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.PreviewComponentDataRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    ComponentID: schematichq.String(
        "component_id",
    ),
}
_, err := client.Components.PreviewComponentData(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**componentID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## planbundle
<details><summary><code>client.Planbundle.CreateCustomPlanBundle(request) -> *schematichq.CreateCustomPlanBundleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateCustomPlanBundleRequestBody{
    BillingProduct: &schematichq.UpsertBillingProductRequestBody{
        ChargeType: schematichq.ChargeTypeFree,
        IsTrialable: true,
    },
    Entitlements: []*schematichq.PlanBundleEntitlementRequestBody{
        &schematichq.PlanBundleEntitlementRequestBody{
            Action: schematichq.PlanBundleActionCreate,
        },
    },
    Plan: &schematichq.CreateCustomPlanBundlePlanRequestBody{
        CompanyID: "company_id",
        Name: "name",
    },
}
_, err := client.Planbundle.CreateCustomPlanBundle(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProduct:** `*schematichq.UpsertBillingProductRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**creditGrants:** `[]*schematichq.PlanBundleCreditGrantRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**entitlements:** `[]*schematichq.PlanBundleEntitlementRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**plan:** `*schematichq.CreateCustomPlanBundlePlanRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**renewalDestination:** `*schematichq.RenewalDestinationRequestBody` — Where the company moves at term end when renewal_policy is migrate_to_plan. Required for that policy and refused for any other.
    
</dd>
</dl>

<dl>
<dd>

**renewalPolicy:** `*schematichq.RenewalPolicy` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planbundle.CreatePlanBundle(request) -> *schematichq.CreatePlanBundleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreatePlanBundleRequestBody{
    Entitlements: []*schematichq.PlanBundleEntitlementRequestBody{
        &schematichq.PlanBundleEntitlementRequestBody{
            Action: schematichq.PlanBundleActionCreate,
        },
    },
    Plan: &schematichq.CreatePlanRequestBody{
        Name: "name",
        PlanType: schematichq.PlanTypePlan,
    },
}
_, err := client.Planbundle.CreatePlanBundle(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProduct:** `*schematichq.UpsertBillingProductRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**creditGrants:** `[]*schematichq.PlanBundleCreditGrantRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**entitlements:** `[]*schematichq.PlanBundleEntitlementRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**plan:** `*schematichq.CreatePlanRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**renewalPolicy:** `*schematichq.RenewalPolicy` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planbundle.UpdatePlanBundle(PlanID, request) -> *schematichq.UpdatePlanBundleResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdatePlanBundleRequestBody{
    Entitlements: []*schematichq.PlanBundleEntitlementRequestBody{
        &schematichq.PlanBundleEntitlementRequestBody{
            Action: schematichq.PlanBundleActionCreate,
        },
    },
    Plan: &schematichq.UpdatePlanRequestBody{
        Name: "name",
    },
}
_, err := client.Planbundle.UpdatePlanBundle(
    context.TODO(),
    "plan_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>

<dl>
<dd>

**billingProduct:** `*schematichq.UpsertBillingProductRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**creditGrants:** `[]*schematichq.PlanBundleCreditGrantRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**entitlements:** `[]*schematichq.PlanBundleEntitlementRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**plan:** `*schematichq.UpdatePlanRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**renewalDestination:** `*schematichq.RenewalDestinationRequestBody` — Where the company moves at term end when the version's renewal_policy is migrate_to_plan. Left out, the version keeps the destination it has; refused for any other policy.
    
</dd>
</dl>

<dl>
<dd>

**renewalPolicy:** `*schematichq.RenewalPolicy` 
    
</dd>
</dl>

<dl>
<dd>

**term:** `*schematichq.PlanVersionTerm` — Which term of a custom plan the edit changes when no plan_version_id names it: current_term, the default, or next_term, which drafts from the staged next term. Refused when the plan's open draft is for the other term.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## customplangrouprollouts
<details><summary><code>client.Customplangrouprollouts.ListGroupRollouts() -> *schematichq.ListGroupRolloutsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListGroupRolloutsRequest{
    PlanID: "plan_id",
}
_, err := client.Customplangrouprollouts.ListGroupRollouts(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Customplangrouprollouts.GetGroupRollout(CustomPlanGroupRolloutID) -> *schematichq.GetGroupRolloutResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Customplangrouprollouts.GetGroupRollout(
    context.TODO(),
    "custom_plan_group_rollout_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**customPlanGroupRolloutID:** `string` — custom_plan_group_rollout_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Customplangrouprollouts.CopyCustomPlan(PlanID, request) -> *schematichq.CopyCustomPlanResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CopyCustomPlanRequestBody{
    CompanyID: "company_id",
}
_, err := client.Customplangrouprollouts.CopyCustomPlan(
    context.TODO(),
    "plan_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>

<dl>
<dd>

**companyID:** `string` — The company the copy is for, such as a location the plan's company pays for.
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` — The copy's name. Defaults to the source plan's.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Customplangrouprollouts.PreviewGroupRollout(PlanID) -> *schematichq.PreviewGroupRolloutResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.PreviewGroupRolloutRequest{
    FromPlanVersionID: schematichq.String(
        "from_plan_version_id",
    ),
    ToPlanVersionID: schematichq.String(
        "to_plan_version_id",
    ),
}
_, err := client.Customplangrouprollouts.PreviewGroupRollout(
    context.TODO(),
    "plan_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>

<dl>
<dd>

**fromPlanVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**toPlanVersionID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Customplangrouprollouts.StartGroupRollout(PlanID, request) -> *schematichq.StartGroupRolloutResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.StartGroupRolloutRequestBody{
    ExcludedCompanyIDs: []string{
        "excluded_company_ids",
    },
}
_, err := client.Customplangrouprollouts.StartGroupRollout(
    context.TODO(),
    "plan_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planID:** `string` — plan_id
    
</dd>
</dl>

<dl>
<dd>

**excludedCompanyIDs:** `[]string` — Companies the payer pays for whose custom plans keep their current version.
    
</dd>
</dl>

<dl>
<dd>

**fromPlanVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**toPlanVersionID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## dataexports
<details><summary><code>client.Dataexports.ListDataExports() -> *schematichq.ListDataExportsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListDataExportsRequest{
    ExportType: schematichq.DataExportTypeAuditLog.Ptr(),
    Status: schematichq.DataExportStatusFailure.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Dataexports.ListDataExports(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**exportType:** `*schematichq.DataExportType` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.DataExportStatus` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Dataexports.CreateDataExport(request) -> *schematichq.CreateDataExportResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateDataExportRequestBody{
    ExportType: schematichq.DataExportTypeAuditLog,
    OutputFileType: schematichq.DataExportOutputFileTypeCsv,
}
_, err := client.Dataexports.CreateDataExport(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**exportType:** `schematichq.DataExportType` 
    
</dd>
</dl>

<dl>
<dd>

**metadata:** `*schematichq.DataExportMetadata` 
    
</dd>
</dl>

<dl>
<dd>

**notificationEmailRecipientEmailAddresses:** `[]string` — Account member emails to notify when the export completes; empty means the artifact is only retrievable via the API
    
</dd>
</dl>

<dl>
<dd>

**outputFileType:** `schematichq.DataExportOutputFileType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Dataexports.GetDataExport(DataExportID) -> *schematichq.GetDataExportResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Dataexports.GetDataExport(
    context.TODO(),
    "data_export_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**dataExportID:** `string` — data_export_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Dataexports.GetDataExportArtifact(DataExportID) -> string</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Dataexports.GetDataExportArtifact(
    context.TODO(),
    "data_export_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**dataExportID:** `string` — data_export_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## events
<details><summary><code>client.Events.CreateEventBatch(request) -> *schematichq.CreateEventBatchResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateEventBatchRequestBody{
    Events: []*schematichq.CreateEventRequestBody{
        &schematichq.CreateEventRequestBody{
            EventType: schematichq.EventTypeFlagCheck,
        },
    },
}
_, err := client.Events.CreateEventBatch(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**events:** `[]*schematichq.CreateEventRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.GetEventSummaries() -> *schematichq.GetEventSummariesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetEventSummariesRequest{
    Q: schematichq.String(
        "q",
    ),
    EventSubtypes: []*string{
        schematichq.String(
            "event_subtypes",
        ),
    },
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Events.GetEventSummaries(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**eventSubtypes:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.ListEvents() -> *schematichq.ListEventsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListEventsRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    EventSubtype: schematichq.String(
        "event_subtype",
    ),
    EventTypes: []*schematichq.EventType{
        schematichq.EventTypeFlagCheck.Ptr(),
    },
    FlagID: schematichq.String(
        "flag_id",
    ),
    IdempotencyKey: schematichq.String(
        "idempotency_key",
    ),
    UserID: schematichq.String(
        "user_id",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Events.ListEvents(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**eventSubtype:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**eventTypes:** `*schematichq.EventType` 
    
</dd>
</dl>

<dl>
<dd>

**flagID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**userID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.CreateEvent(request) -> *schematichq.CreateEventResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateEventRequestBody{
    EventType: schematichq.EventTypeFlagCheck,
}
_, err := client.Events.CreateEvent(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.CreateEventRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.GetEvent(EventID) -> *schematichq.GetEventResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Events.GetEvent(
    context.TODO(),
    "event_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**eventID:** `string` — event_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.GetInferenceCost() -> *schematichq.GetInferenceCostResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetInferenceCostRequest{
    EndTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
    StartTime: schematichq.Time(
        schematichq.MustParseDateTime(
            "2024-01-15T09:30:00Z",
        ),
    ),
}
_, err := client.Events.GetInferenceCost(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**endTime:** `*time.Time` — End of the window (exclusive). Pass together with start_time; when both are omitted, the current calendar month in UTC is used
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `*time.Time` — Start of the window (inclusive). Pass together with end_time; when both are omitted, the current calendar month in UTC is used
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.ListInferenceCostRates() -> *schematichq.ListInferenceCostRatesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListInferenceCostRatesRequest{
    Provider: schematichq.String(
        "provider",
    ),
    ResponseModel: schematichq.String(
        "response_model",
    ),
    Scope: schematichq.InferenceCostRateScopeAccount.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Events.ListInferenceCostRates(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**provider:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**responseModel:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**scope:** `*schematichq.InferenceCostRateScope` — Only list rates from this sheet: list_price for Schematic's list prices, account for the environment's own rate sheet.
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.ListAccountInferenceCostRates() -> *schematichq.ListAccountInferenceCostRatesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListAccountInferenceCostRatesRequest{
    Provider: schematichq.String(
        "provider",
    ),
    ResponseModel: schematichq.String(
        "response_model",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Events.ListAccountInferenceCostRates(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**provider:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**responseModel:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.CreateAccountInferenceCostRate(request) -> *schematichq.CreateAccountInferenceCostRateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateAccountInferenceCostRateRequestBody{
    Provider: "provider",
    Rates: map[string]float64{
        "key": 1.1,
    },
    ResponseModel: "response_model",
    StartingAt: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
}
_, err := client.Events.CreateAccountInferenceCostRate(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**currency:** `*string` — Three-letter currency code the rates are in, matched against the event's currency. Defaults to usd.
    
</dd>
</dl>

<dl>
<dd>

**provider:** `string` — Provider the event reports, such as anthropic or openai. Matched case-insensitively.
    
</dd>
</dl>

<dl>
<dd>

**rates:** `map[string]float64` — Cost of a single token in the row's currency, keyed by input_tokens, cached_input_tokens, cache_creation_input_tokens and output_tokens. input_tokens prices only the input left after the cached and cache-creation subsets, and output_tokens includes reasoning.
    
</dd>
</dl>

<dl>
<dd>

**responseModel:** `string` — Model the response reports. A dated snapshot such as claude-sonnet-4-5-20250929 falls back to the undated name when the sheet has no row for the dated one.
    
</dd>
</dl>

<dl>
<dd>

**startingAt:** `time.Time` — When the rate takes effect. It applies to events captured from then until the next row for the same provider, model and currency.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.UpdateAccountInferenceCostRate(InferenceRateSheetID, request) -> *schematichq.UpdateAccountInferenceCostRateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateAccountInferenceCostRateRequestBody{
    Rates: map[string]float64{
        "key": 1.1,
    },
}
_, err := client.Events.UpdateAccountInferenceCostRate(
    context.TODO(),
    "inference_rate_sheet_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**inferenceRateSheetID:** `string` — inference_rate_sheet_id
    
</dd>
</dl>

<dl>
<dd>

**rates:** `map[string]float64` — Cost of a single token in the row's currency, keyed by input_tokens, cached_input_tokens, cache_creation_input_tokens and output_tokens. input_tokens prices only the input left after the cached and cache-creation subsets, and output_tokens includes reasoning.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.DeleteAccountInferenceCostRate(InferenceRateSheetID) -> *schematichq.DeleteAccountInferenceCostRateResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Events.DeleteAccountInferenceCostRate(
    context.TODO(),
    "inference_rate_sheet_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**inferenceRateSheetID:** `string` — inference_rate_sheet_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.GetOtlpEnvironmentSettings() -> *schematichq.GetOtlpEnvironmentSettingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Events.GetOtlpEnvironmentSettings(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.UpsertOtlpEnvironmentSettings(request) -> *schematichq.UpsertOtlpEnvironmentSettingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertOtlpEnvironmentSettingsRequestBody{
    ToolEventsEnabled: true,
}
_, err := client.Events.UpsertOtlpEnvironmentSettings(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyAttribute:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**companyKey:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**toolEventsEnabled:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**userAttribute:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**userKey:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.DeleteOtlpEnvironmentSettings() -> *schematichq.DeleteOtlpEnvironmentSettingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Events.DeleteOtlpEnvironmentSettings(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Events.GetSegmentIntegrationStatus() -> *schematichq.GetSegmentIntegrationStatusResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Events.GetSegmentIntegrationStatus(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## features
<details><summary><code>client.Features.ListFeatures() -> *schematichq.ListFeaturesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListFeaturesRequest{
    BooleanRequireEvent: schematichq.Bool(
        true,
    ),
    FeatureType: []*schematichq.FeatureType{
        schematichq.FeatureTypeBoolean.Ptr(),
    },
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    ManagedBy: schematichq.BillingProviderTypeMetronome.Ptr(),
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    Q: schematichq.String(
        "q",
    ),
    WithoutCompanyOverrideFor: schematichq.String(
        "without_company_override_for",
    ),
    WithoutPlanEntitlementFor: schematichq.String(
        "without_plan_entitlement_for",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Features.ListFeatures(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**booleanRequireEvent:** `*bool` — Only return boolean features if there is an associated event. Automatically includes boolean in the feature types filter.
    
</dd>
</dl>

<dl>
<dd>

**featureType:** `*schematichq.FeatureType` — Filter by one or more feature types (boolean, event, trait)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**managedBy:** `*schematichq.BillingProviderType` — Filter for features managed by a billing provider, or by Schematic (no billing provider)
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter by plan version ID when used with without_plan_entitlement_for; if not provided, the latest published version is used
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by feature name or ID
    
</dd>
</dl>

<dl>
<dd>

**withoutCompanyOverrideFor:** `*string` — Filter out features that have an unexpired company override for the specified company ID
    
</dd>
</dl>

<dl>
<dd>

**withoutPlanEntitlementFor:** `*string` — Filter out features that already have a plan entitlement for the specified plan ID
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.CreateFeature(request) -> *schematichq.CreateFeatureResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateFeatureRequestBody{
    Description: "description",
    FeatureType: schematichq.FeatureTypeBoolean,
    Name: "name",
}
_, err := client.Features.CreateFeature(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**description:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**eventSource:** `*schematichq.FeatureEventSource` — Which event stream meters this feature; defaults to track, and cannot change after creation. Inference is only valid on event features: their event_subtype matches the event label on inference events, and they meter through credits only.
    
</dd>
</dl>

<dl>
<dd>

**eventSubtype:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**featureType:** `schematichq.FeatureType` 
    
</dd>
</dl>

<dl>
<dd>

**flag:** `*schematichq.CreateOrUpdateFlagRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lifecyclePhase:** `*schematichq.FeatureLifecyclePhase` 
    
</dd>
</dl>

<dl>
<dd>

**maintainerAccountMemberID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**pluralName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**singularName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.GetFeature(FeatureID) -> *schematichq.GetFeatureResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Features.GetFeature(
    context.TODO(),
    "feature_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `string` — feature_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.UpdateFeature(FeatureID, request) -> *schematichq.UpdateFeatureResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateFeatureRequestBody{}
_, err := client.Features.UpdateFeature(
    context.TODO(),
    "feature_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `string` — feature_id
    
</dd>
</dl>

<dl>
<dd>

**description:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**eventSource:** `*schematichq.FeatureEventSource` — Which event stream meters this feature. It is fixed at creation: an update that changes it is rejected.
    
</dd>
</dl>

<dl>
<dd>

**eventSubtype:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**featureType:** `*schematichq.FeatureType` 
    
</dd>
</dl>

<dl>
<dd>

**flag:** `*schematichq.CreateOrUpdateFlagRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lifecyclePhase:** `*schematichq.FeatureLifecyclePhase` 
    
</dd>
</dl>

<dl>
<dd>

**maintainerAccountMemberID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**pluralName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**singularName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.DeleteFeature(FeatureID) -> *schematichq.DeleteFeatureResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Features.DeleteFeature(
    context.TODO(),
    "feature_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `string` — feature_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.UpsertFeatureForBillingProduct(request) -> *schematichq.UpsertFeatureForBillingProductResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateBillingLinkedFeatureRequestBody{
    BillingProvider: schematichq.BillingProviderTypeMetronome,
    Description: "description",
    ExternalResourceID: "external_resource_id",
    FeatureType: schematichq.FeatureTypeBoolean,
    Name: "name",
}
_, err := client.Features.UpsertFeatureForBillingProduct(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingProvider:** `schematichq.BillingProviderType` 
    
</dd>
</dl>

<dl>
<dd>

**description:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**eventSource:** `*schematichq.FeatureEventSource` — Which event stream meters this feature; defaults to track, and cannot change after creation. Inference is only valid on event features: their event_subtype matches the event label on inference events, and they meter through credits only.
    
</dd>
</dl>

<dl>
<dd>

**eventSubtype:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**externalResourceID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**featureType:** `schematichq.FeatureType` 
    
</dd>
</dl>

<dl>
<dd>

**flag:** `*schematichq.CreateOrUpdateFlagRequestBody` 
    
</dd>
</dl>

<dl>
<dd>

**icon:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**lifecyclePhase:** `*schematichq.FeatureLifecyclePhase` 
    
</dd>
</dl>

<dl>
<dd>

**maintainerAccountMemberID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**pluralName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**singularName:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**traitID:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.CountFeatures() -> *schematichq.CountFeaturesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountFeaturesRequest{
    BooleanRequireEvent: schematichq.Bool(
        true,
    ),
    FeatureType: []*schematichq.FeatureType{
        schematichq.FeatureTypeBoolean.Ptr(),
    },
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    ManagedBy: schematichq.BillingProviderTypeMetronome.Ptr(),
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    Q: schematichq.String(
        "q",
    ),
    WithoutCompanyOverrideFor: schematichq.String(
        "without_company_override_for",
    ),
    WithoutPlanEntitlementFor: schematichq.String(
        "without_plan_entitlement_for",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Features.CountFeatures(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**booleanRequireEvent:** `*bool` — Only return boolean features if there is an associated event. Automatically includes boolean in the feature types filter.
    
</dd>
</dl>

<dl>
<dd>

**featureType:** `*schematichq.FeatureType` — Filter by one or more feature types (boolean, event, trait)
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**managedBy:** `*schematichq.BillingProviderType` — Filter for features managed by a billing provider, or by Schematic (no billing provider)
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` — Filter by plan version ID when used with without_plan_entitlement_for; if not provided, the latest published version is used
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by feature name or ID
    
</dd>
</dl>

<dl>
<dd>

**withoutCompanyOverrideFor:** `*string` — Filter out features that have an unexpired company override for the specified company ID
    
</dd>
</dl>

<dl>
<dd>

**withoutPlanEntitlementFor:** `*string` — Filter out features that already have a plan entitlement for the specified plan ID
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.ListFlags() -> *schematichq.ListFlagsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListFlagsRequest{
    FeatureID: schematichq.String(
        "feature_id",
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Features.ListFlags(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by flag name, key, or ID
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.CreateFlag(request) -> *schematichq.CreateFlagResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateFlagRequestBody{
    Description: "description",
    FlagType: schematichq.FlagType(
        "boolean",
    ),
    Key: "key",
    Name: "name",
}
_, err := client.Features.CreateFlag(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.CreateFlagRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.GetFlag(FlagID) -> *schematichq.GetFlagResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Features.GetFlag(
    context.TODO(),
    "flag_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**flagID:** `string` — flag_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.UpdateFlag(FlagID, request) -> *schematichq.UpdateFlagResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateFlagRequestBody{
    Description: "description",
    FlagType: schematichq.FlagType(
        "boolean",
    ),
    Key: "key",
    Name: "name",
}
_, err := client.Features.UpdateFlag(
    context.TODO(),
    "flag_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**flagID:** `string` — flag_id
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.CreateFlagRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.DeleteFlag(FlagID) -> *schematichq.DeleteFlagResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Features.DeleteFlag(
    context.TODO(),
    "flag_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**flagID:** `string` — flag_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.UpdateFlagRules(FlagID, request) -> *schematichq.UpdateFlagRulesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateFlagRulesRequestBody{
    Rules: []*schematichq.CreateOrUpdateRuleRequestBody{
        &schematichq.CreateOrUpdateRuleRequestBody{
            ConditionGroups: []*schematichq.CreateOrUpdateConditionGroupRequestBody{
                &schematichq.CreateOrUpdateConditionGroupRequestBody{
                    Conditions: []*schematichq.CreateOrUpdateConditionRequestBody{
                        &schematichq.CreateOrUpdateConditionRequestBody{
                            ConditionType: schematichq.ConditionTypeBasePlan,
                            Operator: schematichq.ComparableOperatorEq,
                            ResourceIDs: []string{
                                "resource_ids",
                            },
                        },
                    },
                },
            },
            Conditions: []*schematichq.CreateOrUpdateConditionRequestBody{
                &schematichq.CreateOrUpdateConditionRequestBody{
                    ConditionType: schematichq.ConditionTypeBasePlan,
                    Operator: schematichq.ComparableOperatorEq,
                    ResourceIDs: []string{
                        "resource_ids",
                    },
                },
            },
            Name: "name",
            Priority: int64(1000000),
            Value: true,
        },
    },
}
_, err := client.Features.UpdateFlagRules(
    context.TODO(),
    "flag_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**flagID:** `string` — flag_id
    
</dd>
</dl>

<dl>
<dd>

**rules:** `[]*schematichq.CreateOrUpdateRuleRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.CheckFlag(Key, request) -> *schematichq.CheckFlagResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CheckFlagRequestBody{}
_, err := client.Features.CheckFlag(
    context.TODO(),
    "key",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**key:** `string` — key
    
</dd>
</dl>

<dl>
<dd>

**request:** `*schematichq.CheckFlagRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.CheckAndReserveFlag(Key, request) -> *schematichq.CheckAndReserveFlagResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CheckAndReserveFlagRequestBody{}
_, err := client.Features.CheckAndReserveFlag(
    context.TODO(),
    "key",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**key:** `string` — key
    
</dd>
</dl>

<dl>
<dd>

**company:** `map[string]string` 
    
</dd>
</dl>

<dl>
<dd>

**expiresAt:** `*time.Time` — When the hold lapses if no track or inference event settles it; defaults to one minute from now and may be at most 24 hours out. The unspent hold is refunded on expiry
    
</dd>
</dl>

<dl>
<dd>

**idempotencyKey:** `*string` — A caller-chosen key for safe retries: a second request with the same key returns the original reservation instead of taking another hold
    
</dd>
</dl>

<dl>
<dd>

**preflight:** `*schematichq.PreflightRequestBody` — Hypothetical usage to evaluate the flag against. When credit_cost names the entitlement's credit, that cost is what gets held; otherwise, when event_quantities names the entitlement's event subtype, the hold is that event priced at the entitlement's consumption rate and quantity rates, and quantity is ignored; otherwise the hold is the entitlement's consumption rate times quantity, or, when quantity is omitted, times the usage stated here
    
</dd>
</dl>

<dl>
<dd>

**quantity:** `*float64` — Units of the feature the operation will consume. Sets the hold size together with the entitlement's consumption rate, and is echoed back on the reservation for the settling track event. When it is omitted the units come from preflight.event_usage.quantity, if that event subtype is the entitlement's, else from preflight.usage, else 1. Ignored when preflight.event_quantities names the entitlement's event subtype, whose quantity is used instead
    
</dd>
</dl>

<dl>
<dd>

**user:** `map[string]string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.CheckFlags(request) -> *schematichq.CheckFlagsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CheckFlagRequestBody{}
_, err := client.Features.CheckFlags(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.CheckFlagRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.CheckFlagsBulk(request) -> *schematichq.CheckFlagsBulkResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CheckFlagsBulkRequestBody{
    Contexts: []*schematichq.CheckFlagRequestBody{
        &schematichq.CheckFlagRequestBody{},
    },
}
_, err := client.Features.CheckFlagsBulk(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**contexts:** `[]*schematichq.CheckFlagRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Features.CountFlags() -> *schematichq.CountFlagsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountFlagsRequest{
    FeatureID: schematichq.String(
        "feature_id",
    ),
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Features.CountFlags(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` — Search by flag name, key, or ID
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## insights
<details><summary><code>client.Insights.GetActivity() -> *schematichq.GetActivityResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetActivityRequest{
    Limit: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Insights.GetActivity(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**limit:** `*int64` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Insights.GetEnvironmentFeatureUsageTimeSeries() -> *schematichq.GetEnvironmentFeatureUsageTimeSeriesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetEnvironmentFeatureUsageTimeSeriesRequest{
    EndTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    FeatureID: "feature_id",
    Granularity: schematichq.TimeSeriesGranularityDaily.Ptr(),
    StartTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
}
_, err := client.Insights.GetEnvironmentFeatureUsageTimeSeries(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**endTime:** `time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**granularity:** `*schematichq.TimeSeriesGranularity` 
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `time.Time` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Insights.GetPlanGrowth() -> *schematichq.GetPlanGrowthResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetPlanGrowthRequest{
    Months: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Insights.GetPlanGrowth(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**months:** `*int64` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Insights.GetSummary() -> *schematichq.GetSummaryResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Insights.GetSummary(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Insights.GetTopFeaturesByUsage() -> *schematichq.GetTopFeaturesByUsageResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetTopFeaturesByUsageRequest{
    EndTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    StartTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
}
_, err := client.Insights.GetTopFeaturesByUsage(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**endTime:** `time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `time.Time` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Insights.GetEnvironmentTraitUsageTimeSeries() -> *schematichq.GetEnvironmentTraitUsageTimeSeriesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetEnvironmentTraitUsageTimeSeriesRequest{
    EndTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    FeatureID: "feature_id",
    Granularity: schematichq.TimeSeriesGranularityDaily.Ptr(),
    StartTime: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
}
_, err := client.Insights.GetEnvironmentTraitUsageTimeSeries(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**endTime:** `time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**featureID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**granularity:** `*schematichq.TimeSeriesGranularity` 
    
</dd>
</dl>

<dl>
<dd>

**startTime:** `time.Time` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## integrationsapi
<details><summary><code>client.Integrationsapi.RunIntegration(IntegrationID) -> *schematichq.RunIntegrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.RunIntegration(
    context.TODO(),
    "integration_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**integrationID:** `string` — integration_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.RunIntegrationPartial(IntegrationID, request) -> *schematichq.RunIntegrationPartialResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.RunIntegrationPartialRequestBody{
    ResourceTypes: []string{
        "resource_types",
    },
}
_, err := client.Integrationsapi.RunIntegrationPartial(
    context.TODO(),
    "integration_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**integrationID:** `string` — integration_id
    
</dd>
</dl>

<dl>
<dd>

**resourceTypes:** `[]string` — The resource types to import, such as products, customers or subscriptions.
    
</dd>
</dl>

<dl>
<dd>

**since:** `*time.Time` — Import only records updated on or after this time. Zuora applies it to accounts and subscriptions; other integrations and catalogs ignore it. When omitted, everything is imported.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.ListIntegrations() -> *schematichq.ListIntegrationsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListIntegrationsRequest{
    BillingOnly: schematichq.Bool(
        true,
    ),
    ExcludeIDs: []*string{
        schematichq.String(
            "exclude_ids",
        ),
    },
    ID: schematichq.String(
        "id",
    ),
    State: schematichq.IntegrationStateActive.Ptr(),
    Type: schematichq.IntegrationTypeClerk.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Integrationsapi.ListIntegrations(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**billingOnly:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**excludeIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**id:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**state:** `*schematichq.IntegrationState` 
    
</dd>
</dl>

<dl>
<dd>

**type_:** `*schematichq.IntegrationType` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.GetIntegrationWebhookURL(Type) -> *schematichq.GetIntegrationWebhookURLResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.GetIntegrationWebhookURL(
    context.TODO(),
    "type",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**type_:** `string` — type
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.InstallIntegration(request) -> *schematichq.InstallIntegrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.InstallIntegrationRequestBody{
    Type: schematichq.IntegrationTypeClerk,
}
_, err := client.Integrationsapi.InstallIntegration(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.InstallIntegrationRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.StartDataImport(request) -> *schematichq.StartDataImportResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.StartDataImportRequestBody{
    IntegrationID: "integration_id",
}
_, err := client.Integrationsapi.StartDataImport(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyMatchingCriteria:** `*schematichq.CompanyMatchingCriteria` 
    
</dd>
</dl>

<dl>
<dd>

**companyMatchingField:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**integrationID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.LoadSampleDataSet() -> *schematichq.LoadSampleDataSetResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.LoadSampleDataSet(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.SetStripePaymentsOnly(request) -> *schematichq.SetStripePaymentsOnlyResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.SetStripePaymentsOnlyRequestBody{}
_, err := client.Integrationsapi.SetStripePaymentsOnly(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**paymentsOnly:** `*bool` — True to have Stripe only collect payments on the invoices Schematic issues. False to have Stripe bill as well.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.GetStripeSandboxClaimLink() -> *schematichq.GetStripeSandboxClaimLinkResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.GetStripeSandboxClaimLink(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.GetStripeSandboxKeys() -> *schematichq.GetStripeSandboxKeysResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.GetStripeSandboxKeys(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.ClaimStripeSandboxKeys(request) -> *schematichq.ClaimStripeSandboxKeysResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ClaimStripeSandboxKeysRequestBody{
    Token: "token",
}
_, err := client.Integrationsapi.ClaimStripeSandboxKeys(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**token:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.AssumeStripeInstalled(request) -> *schematichq.AssumeStripeInstalledResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.InstallIntegrationRequestBody{
    Type: schematichq.IntegrationTypeClerk,
}
_, err := client.Integrationsapi.AssumeStripeInstalled(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.InstallIntegrationRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.InstallStripe(request) -> *schematichq.InstallStripeResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.InstallIntegrationRequestBody{
    Type: schematichq.IntegrationTypeClerk,
}
_, err := client.Integrationsapi.InstallStripe(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**request:** `*schematichq.InstallIntegrationRequestBody` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.InstallStripeClaimableSandbox(request) -> *schematichq.InstallStripeClaimableSandboxResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.InstallStripeSandboxRequestBody{
    Email: "email",
}
_, err := client.Integrationsapi.InstallStripeClaimableSandbox(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**country:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**email:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**seedSampleData:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.ListStripeSandboxCountries() -> *schematichq.ListStripeSandboxCountriesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.ListStripeSandboxCountries(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.UninstallIntegration(IntegrationID) -> *schematichq.UninstallIntegrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.UninstallIntegration(
    context.TODO(),
    "integration_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**integrationID:** `string` — integration_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.GetZuoraCalloutSigningSecret() -> *schematichq.GetZuoraCalloutSigningSecretResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.GetZuoraCalloutSigningSecret(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.DeleteZuoraCallout(Event) -> *schematichq.DeleteZuoraCalloutResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.DeleteZuoraCallout(
    context.TODO(),
    "event",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**event:** `string` — event
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.RetryZuoraCalloutSetup(request) -> *schematichq.RetryZuoraCalloutSetupResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.RetryZuoraCalloutSetupRequestBody{}
_, err := client.Integrationsapi.RetryZuoraCalloutSetup(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**event:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.ListZuoraCreditBundleMappings() -> *schematichq.ListZuoraCreditBundleMappingsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListZuoraCreditBundleMappingsRequest{
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Integrationsapi.ListZuoraCreditBundleMappings(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.UpsertZuoraCreditBundleMapping(request) -> *schematichq.UpsertZuoraCreditBundleMappingResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpsertZuoraCreditBundleMappingRequestBody{
    CreditBundleID: "credit_bundle_id",
    RatePlanID: "rate_plan_id",
}
_, err := client.Integrationsapi.UpsertZuoraCreditBundleMapping(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditBundleID:** `string` — The credit bundle a payment for the rate plan grants
    
</dd>
</dl>

<dl>
<dd>

**ratePlanID:** `string` — ID of the Zuora product rate plan the credit bundle is sold as
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.DeleteZuoraCreditBundleMapping(MappingID) -> *schematichq.DeleteZuoraCreditBundleMappingResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.DeleteZuoraCreditBundleMapping(
    context.TODO(),
    "mapping_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**mappingID:** `string` — mapping_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.GetZuoraConnectionHealth() -> *schematichq.GetZuoraConnectionHealthResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.GetZuoraConnectionHealth(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Integrationsapi.GetZuoraNotifications() -> *schematichq.GetZuoraNotificationsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Integrationsapi.GetZuoraNotifications(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## licenses
<details><summary><code>client.Licenses.ListLicenses() -> *schematichq.ListLicensesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListLicensesRequest{
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Name: schematichq.String(
        "name",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Licenses.ListLicenses(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Licenses.GetSingleLicense(LicenseID) -> *schematichq.GetSingleLicenseResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Licenses.GetSingleLicense(
    context.TODO(),
    "license_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**licenseID:** `string` — license_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Licenses.CountLicenses() -> *schematichq.CountLicensesResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountLicensesRequest{
    FeatureIDs: []*string{
        schematichq.String(
            "feature_ids",
        ),
    },
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Name: schematichq.String(
        "name",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Licenses.CountLicenses(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureIDs:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## plangroups
<details><summary><code>client.Plangroups.GetPlanGroup() -> *schematichq.GetPlanGroupResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.GetPlanGroupRequest{
    IncludeCompanyCounts: schematichq.Bool(
        true,
    ),
}
_, err := client.Plangroups.GetPlanGroup(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**includeCompanyCounts:** `*bool` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plangroups.CreatePlanGroup(request) -> *schematichq.CreatePlanGroupResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreatePlanGroupRequestBody{
    AddOnIDs: []string{
        "add_on_ids",
    },
    CheckoutCollectAddress: true,
    CheckoutCollectEmail: true,
    CheckoutCollectPhone: true,
    CheckoutCollectTaxID: true,
    EnableTaxCollection: true,
    OptInEnabled: true,
    OrderedAddOns: []*schematichq.OrderedPlansInGroup{
        &schematichq.OrderedPlansInGroup{
            PlanID: "plan_id",
        },
    },
    OrderedBundleList: []*schematichq.PlanGroupBundleOrder{
        &schematichq.PlanGroupBundleOrder{
            BundleID: "bundleId",
        },
    },
    OrderedPlans: []*schematichq.OrderedPlansInGroup{
        &schematichq.OrderedPlansInGroup{
            PlanID: "plan_id",
        },
    },
    PreventDowngradesWhenOverLimit: true,
    PreventSelfServiceDowngrade: true,
    ProrationBehavior: schematichq.ProrationBehaviorCreateProrations,
    ShowAsMonthlyPrices: true,
    ShowCredits: true,
    ShowEstimatedTotal: true,
    ShowFeatureDescription: true,
    ShowHardLimit: true,
    ShowPeriodToggle: true,
    ShowZeroPriceAsFree: true,
    SyncCustomerBillingDetails: true,
}
_, err := client.Plangroups.CreatePlanGroup(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**addOnCompatibilities:** `[]*schematichq.CompatiblePlans` 
    
</dd>
</dl>

<dl>
<dd>

**addOnIDs:** `[]string` — Use OrderedAddOns instead
    
</dd>
</dl>

<dl>
<dd>

**checkoutBundlePurchaseBehavior:** `*schematichq.CheckoutBundlePurchaseBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutCollectAddress:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutCollectEmail:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutCollectPhone:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutCollectTaxID:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**customCheckoutFields:** `[]*schematichq.CheckoutFieldInput` 
    
</dd>
</dl>

<dl>
<dd>

**customPlanConfig:** `*schematichq.CustomPlanConfig` 
    
</dd>
</dl>

<dl>
<dd>

**customPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**enableTaxCollection:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**fallbackPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**initialPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**initialPlanPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**optInEnabled:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**optInText:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**optInTitle:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**orderedAddOns:** `[]*schematichq.OrderedPlansInGroup` 
    
</dd>
</dl>

<dl>
<dd>

**orderedBundleList:** `[]*schematichq.PlanGroupBundleOrder` 
    
</dd>
</dl>

<dl>
<dd>

**orderedPlans:** `[]*schematichq.OrderedPlansInGroup` 
    
</dd>
</dl>

<dl>
<dd>

**preventDowngradesWhenOverLimit:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**preventSelfServiceDowngrade:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**preventSelfServiceDowngradeButtonText:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**preventSelfServiceDowngradeURL:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**prorationBehavior:** `schematichq.ProrationBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**scheduledDowngradeBehavior:** `*schematichq.ScheduledDowngradeConfigBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**scheduledDowngradePreventWhenOverLimit:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**showAsMonthlyPrices:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showCredits:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showEstimatedTotal:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showFeatureDescription:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showHardLimit:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showPeriodToggle:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showZeroPriceAsFree:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**syncCustomerBillingDetails:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**trialDays:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**trialEligibilityPerPlan:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**trialExpiryPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**trialExpiryPlanPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**trialPaymentMethodRequired:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**upgradeActivation:** `*schematichq.UpgradeActivation` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Plangroups.UpdatePlanGroup(PlanGroupID, request) -> *schematichq.UpdatePlanGroupResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdatePlanGroupRequestBody{
    AddOnIDs: []string{
        "add_on_ids",
    },
    CheckoutCollectAddress: true,
    CheckoutCollectEmail: true,
    CheckoutCollectPhone: true,
    CheckoutCollectTaxID: true,
    EnableTaxCollection: true,
    OptInEnabled: true,
    OrderedAddOns: []*schematichq.OrderedPlansInGroup{
        &schematichq.OrderedPlansInGroup{
            PlanID: "plan_id",
        },
    },
    OrderedBundleList: []*schematichq.PlanGroupBundleOrder{
        &schematichq.PlanGroupBundleOrder{
            BundleID: "bundleId",
        },
    },
    OrderedPlans: []*schematichq.OrderedPlansInGroup{
        &schematichq.OrderedPlansInGroup{
            PlanID: "plan_id",
        },
    },
    PreventDowngradesWhenOverLimit: true,
    PreventSelfServiceDowngrade: true,
    ProrationBehavior: schematichq.ProrationBehaviorCreateProrations,
    ShowAsMonthlyPrices: true,
    ShowCredits: true,
    ShowEstimatedTotal: true,
    ShowFeatureDescription: true,
    ShowHardLimit: true,
    ShowPeriodToggle: true,
    ShowZeroPriceAsFree: true,
    SyncCustomerBillingDetails: true,
}
_, err := client.Plangroups.UpdatePlanGroup(
    context.TODO(),
    "plan_group_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planGroupID:** `string` — plan_group_id
    
</dd>
</dl>

<dl>
<dd>

**addOnCompatibilities:** `[]*schematichq.CompatiblePlans` 
    
</dd>
</dl>

<dl>
<dd>

**addOnIDs:** `[]string` — Use OrderedAddOns instead
    
</dd>
</dl>

<dl>
<dd>

**checkoutBundlePurchaseBehavior:** `*schematichq.CheckoutBundlePurchaseBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutCollectAddress:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutCollectEmail:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutCollectPhone:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**checkoutCollectTaxID:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**customCheckoutFields:** `[]*schematichq.CheckoutFieldInput` 
    
</dd>
</dl>

<dl>
<dd>

**customPlanConfig:** `*schematichq.CustomPlanConfig` 
    
</dd>
</dl>

<dl>
<dd>

**customPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**enableTaxCollection:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**fallbackPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**initialPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**initialPlanPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**optInEnabled:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**optInText:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**optInTitle:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**orderedAddOns:** `[]*schematichq.OrderedPlansInGroup` 
    
</dd>
</dl>

<dl>
<dd>

**orderedBundleList:** `[]*schematichq.PlanGroupBundleOrder` 
    
</dd>
</dl>

<dl>
<dd>

**orderedPlans:** `[]*schematichq.OrderedPlansInGroup` 
    
</dd>
</dl>

<dl>
<dd>

**preventDowngradesWhenOverLimit:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**preventSelfServiceDowngrade:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**preventSelfServiceDowngradeButtonText:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**preventSelfServiceDowngradeURL:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**prorationBehavior:** `schematichq.ProrationBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**scheduledDowngradeBehavior:** `*schematichq.ScheduledDowngradeConfigBehavior` 
    
</dd>
</dl>

<dl>
<dd>

**scheduledDowngradePreventWhenOverLimit:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**showAsMonthlyPrices:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showCredits:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showEstimatedTotal:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showFeatureDescription:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showHardLimit:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showPeriodToggle:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**showZeroPriceAsFree:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**syncCustomerBillingDetails:** `bool` 
    
</dd>
</dl>

<dl>
<dd>

**trialDays:** `*int64` 
    
</dd>
</dl>

<dl>
<dd>

**trialEligibilityPerPlan:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**trialExpiryPlanID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**trialExpiryPlanPriceID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**trialPaymentMethodRequired:** `*bool` 
    
</dd>
</dl>

<dl>
<dd>

**upgradeActivation:** `*schematichq.UpgradeActivation` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## planmigrations
<details><summary><code>client.Planmigrations.ListCompanyMigrations() -> *schematichq.ListCompanyMigrationsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListCompanyMigrationsRequest{
    MigrationID: "migration_id",
    Q: schematichq.String(
        "q",
    ),
    Status: schematichq.PlanVersionCompanyMigrationStatusCancelled.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Planmigrations.ListCompanyMigrations(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**migrationID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.PlanVersionCompanyMigrationStatus` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.RetryCompanyMigration(PlanVersionCompanyMigrationID) -> *schematichq.RetryCompanyMigrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Planmigrations.RetryCompanyMigration(
    context.TODO(),
    "plan_version_company_migration_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionCompanyMigrationID:** `string` — plan_version_company_migration_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.CountCompanyMigrations() -> *schematichq.CountCompanyMigrationsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountCompanyMigrationsRequest{
    MigrationID: "migration_id",
    Q: schematichq.String(
        "q",
    ),
    Status: schematichq.PlanVersionCompanyMigrationStatusCancelled.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Planmigrations.CountCompanyMigrations(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**migrationID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.PlanVersionCompanyMigrationStatus` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.ListMigrations() -> *schematichq.ListMigrationsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListMigrationsRequest{
    FeatureID: schematichq.String(
        "feature_id",
    ),
    FeaturePlanRolloutID: schematichq.String(
        "feature_plan_rollout_id",
    ),
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    Status: schematichq.PlanVersionMigrationStatusCancelled.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Planmigrations.ListMigrations(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**featurePlanRolloutID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.PlanVersionMigrationStatus` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.CreateMigration(request) -> *schematichq.CreateMigrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateMigrationInput{
    PlanID: "plan_id",
    PlanVersionIDTo: "plan_version_id_to",
    Strategy: schematichq.PlanVersionMigrationStrategyEndOfBillingPeriod,
    TargetPlanType: schematichq.PlanTypePlan,
}
_, err := client.Planmigrations.CreateMigration(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyIDs:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**excludedCompanyIDs:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**planID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDTo:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDsFrom:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**prorationBehavior:** `*schematichq.MigrationProrationBehavior` — How Stripe handles the price difference when companies are migrated. With strategy immediate, omitted means create_prorations. With end_of_billing_period only none is accepted and means the same as omitting it: the change lands on the renewal boundary, so there is nothing to prorate. With scheduled any value is accepted and omitted means none.
    
</dd>
</dl>

<dl>
<dd>

**scheduledAt:** `*time.Time` — When every company moves, for strategy scheduled. Must be in the future; the migration runs within about a minute of this time. Not accepted with other strategies.
    
</dd>
</dl>

<dl>
<dd>

**strategy:** `schematichq.PlanVersionMigrationStrategy` 
    
</dd>
</dl>

<dl>
<dd>

**targetPlanType:** `schematichq.PlanType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.GetMigration(PlanVersionMigrationID) -> *schematichq.GetMigrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Planmigrations.GetMigration(
    context.TODO(),
    "plan_version_migration_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionMigrationID:** `string` — plan_version_migration_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.CancelMigration(PlanVersionMigrationID) -> *schematichq.CancelMigrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Planmigrations.CancelMigration(
    context.TODO(),
    "plan_version_migration_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionMigrationID:** `string` — plan_version_migration_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.CompleteMigrationNow(PlanVersionMigrationID, request) -> *schematichq.CompleteMigrationNowResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CompleteMigrationNowRequestBody{}
_, err := client.Planmigrations.CompleteMigrationNow(
    context.TODO(),
    "plan_version_migration_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionMigrationID:** `string` — plan_version_migration_id
    
</dd>
</dl>

<dl>
<dd>

**prorationBehavior:** `*schematichq.MigrationProrationBehavior` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.ReopenNextTerm(PlanVersionMigrationID) -> *schematichq.ReopenNextTermResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Planmigrations.ReopenNextTerm(
    context.TODO(),
    "plan_version_migration_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionMigrationID:** `string` — plan_version_migration_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.RetryMigration(PlanVersionMigrationID, request) -> *schematichq.RetryMigrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.RetryMigrationRequestBody{
    ErrorCodes: []schematichq.MigrationErrorCode{
        schematichq.MigrationErrorCodeAmbiguousSubscriptionItem,
    },
}
_, err := client.Planmigrations.RetryMigration(
    context.TODO(),
    "plan_version_migration_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionMigrationID:** `string` — plan_version_migration_id
    
</dd>
</dl>

<dl>
<dd>

**errorCodes:** `[]schematichq.MigrationErrorCode` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.RetryNextTerm(PlanVersionMigrationID) -> *schematichq.RetryNextTermResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Planmigrations.RetryNextTerm(
    context.TODO(),
    "plan_version_migration_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**planVersionMigrationID:** `string` — plan_version_migration_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.CountMigrations() -> *schematichq.CountMigrationsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountMigrationsRequest{
    FeatureID: schematichq.String(
        "feature_id",
    ),
    FeaturePlanRolloutID: schematichq.String(
        "feature_plan_rollout_id",
    ),
    PlanVersionID: schematichq.String(
        "plan_version_id",
    ),
    Status: schematichq.PlanVersionMigrationStatusCancelled.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Planmigrations.CountMigrations(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**featureID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**featurePlanRolloutID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.PlanVersionMigrationStatus` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Planmigrations.PreviewMigration(request) -> *schematichq.PreviewMigrationResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.PreviewMigrationRequestBody{
    PlanID: "plan_id",
    PlanVersionIDTo: "plan_version_id_to",
    TargetPlanType: schematichq.PlanTypePlan,
}
_, err := client.Planmigrations.PreviewMigration(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyIDs:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**planID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDTo:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**planVersionIDsFrom:** `[]string` 
    
</dd>
</dl>

<dl>
<dd>

**targetPlanType:** `schematichq.PlanType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## componentspublic
<details><summary><code>client.Componentspublic.GetPublicPlans() -> *schematichq.GetPublicPlansResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Componentspublic.GetPublicPlans(
    context.TODO(),
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## scheduledcheckout
<details><summary><code>client.Scheduledcheckout.ListScheduledCheckouts() -> *schematichq.ListScheduledCheckoutsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListScheduledCheckoutsRequest{
    CompanyID: schematichq.String(
        "company_id",
    ),
    Status: schematichq.ScheduledCheckoutStatusCancelled.Ptr(),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Scheduledcheckout.ListScheduledCheckouts(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.ScheduledCheckoutStatus` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Scheduledcheckout.CreateScheduledCheckout(request) -> *schematichq.CreateScheduledCheckoutResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateScheduledCheckoutRequest{
    CompanyID: "company_id",
    ExecuteAfter: schematichq.MustParseDateTime(
        "2024-01-15T09:30:00Z",
    ),
    FromPlanID: "from_plan_id",
    ToPlanID: "to_plan_id",
}
_, err := client.Scheduledcheckout.CreateScheduledCheckout(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**companyID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**executeAfter:** `time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**fromPlanID:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**toPlanID:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Scheduledcheckout.GetScheduledCheckout(ScheduledCheckoutID) -> *schematichq.GetScheduledCheckoutResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Scheduledcheckout.GetScheduledCheckout(
    context.TODO(),
    "scheduled_checkout_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**scheduledCheckoutID:** `string` — scheduled_checkout_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Scheduledcheckout.UpdateScheduledCheckout(ScheduledCheckoutID, request) -> *schematichq.UpdateScheduledCheckoutResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateScheduledCheckoutRequest{}
_, err := client.Scheduledcheckout.UpdateScheduledCheckout(
    context.TODO(),
    "scheduled_checkout_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**scheduledCheckoutID:** `string` — scheduled_checkout_id
    
</dd>
</dl>

<dl>
<dd>

**executeAfter:** `*time.Time` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.ScheduledCheckoutStatus` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## accesstokens
<details><summary><code>client.Accesstokens.IssueTemporaryAccessToken(request) -> *schematichq.IssueTemporaryAccessTokenResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.IssueTemporaryAccessTokenRequestBody{
    Lookup: map[string]string{
        "key": "value",
    },
    ResourceType: schematichq.TemporaryAccessTokenResourceType(
        "company",
    ),
}
_, err := client.Accesstokens.IssueTemporaryAccessToken(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**lookup:** `map[string]string` — Key-value pairs that identify the company the token is for, such as {"id": "your-company-id"}.
    
</dd>
</dl>

<dl>
<dd>

**resourceType:** `schematichq.TemporaryAccessTokenResourceType` 
    
</dd>
</dl>

<dl>
<dd>

**scopes:** `map[string]map[string]string` — Optional scopes that limit what the token can reach, keyed by scope type. Each value identifies the resource, such as {"catalog": {"id": "catalog_abc"}}. A catalog scope limits the token to reading and checking out from that catalog. Without scopes, the token can use every catalog.
    
</dd>
</dl>

<dl>
<dd>

**userLookup:** `map[string]string` — Optional key-value pairs that identify the user of your app the token is for, such as {"email": "user@example.com"}. The user must belong to the company named by lookup. Writes made with the token are attributed to this user in the audit log; the token's access is the same either way.
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

## webhooks
<details><summary><code>client.Webhooks.ListWebhookEvents() -> *schematichq.ListWebhookEventsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListWebhookEventsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    WebhookID: schematichq.String(
        "webhook_id",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Webhooks.ListWebhookEvents(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**webhookID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.GetWebhookEvent(WebhookEventID) -> *schematichq.GetWebhookEventResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Webhooks.GetWebhookEvent(
    context.TODO(),
    "webhook_event_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookEventID:** `string` — webhook_event_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.CountWebhookEvents() -> *schematichq.CountWebhookEventsResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountWebhookEventsRequest{
    IDs: []*string{
        schematichq.String(
            "ids",
        ),
    },
    Q: schematichq.String(
        "q",
    ),
    WebhookID: schematichq.String(
        "webhook_id",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Webhooks.CountWebhookEvents(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**ids:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**webhookID:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.ListWebhooks() -> *schematichq.ListWebhooksResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.ListWebhooksRequest{
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Webhooks.ListWebhooks(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.CreateWebhook(request) -> *schematichq.CreateWebhookResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CreateWebhookRequestBody{
    Name: "name",
    RequestTypes: []schematichq.WebhookRequestType{
        schematichq.WebhookRequestTypeSubscriptionTrialEnded,
    },
    URL: "url",
}
_, err := client.Webhooks.CreateWebhook(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**creditTriggerConfigs:** `[]*schematichq.CreditTriggerConfig` 
    
</dd>
</dl>

<dl>
<dd>

**entitlementTriggerConfigs:** `[]*schematichq.EntitlementTriggerConfig` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `string` 
    
</dd>
</dl>

<dl>
<dd>

**requestTypes:** `[]schematichq.WebhookRequestType` 
    
</dd>
</dl>

<dl>
<dd>

**url:** `string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.GetWebhook(WebhookID) -> *schematichq.GetWebhookResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Webhooks.GetWebhook(
    context.TODO(),
    "webhook_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` — webhook_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.UpdateWebhook(WebhookID, request) -> *schematichq.UpdateWebhookResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.UpdateWebhookRequestBody{}
_, err := client.Webhooks.UpdateWebhook(
    context.TODO(),
    "webhook_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` — webhook_id
    
</dd>
</dl>

<dl>
<dd>

**creditTriggerConfigs:** `[]*schematichq.CreditTriggerConfig` 
    
</dd>
</dl>

<dl>
<dd>

**entitlementTriggerConfigs:** `[]*schematichq.EntitlementTriggerConfig` 
    
</dd>
</dl>

<dl>
<dd>

**name:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**requestTypes:** `[]schematichq.WebhookRequestType` 
    
</dd>
</dl>

<dl>
<dd>

**status:** `*schematichq.WebhookStatus` 
    
</dd>
</dl>

<dl>
<dd>

**url:** `*string` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.DeleteWebhook(WebhookID) -> *schematichq.DeleteWebhookResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
_, err := client.Webhooks.DeleteWebhook(
    context.TODO(),
    "webhook_id",
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` — webhook_id
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.SendTestWebhookAction(WebhookID, request) -> *schematichq.SendTestWebhookActionResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.TestWebhookRequestBody{
    RequestType: schematichq.WebhookRequestTypeSubscriptionTrialEnded,
}
_, err := client.Webhooks.SendTestWebhookAction(
    context.TODO(),
    "webhook_id",
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**webhookID:** `string` — webhook_id
    
</dd>
</dl>

<dl>
<dd>

**requestType:** `schematichq.WebhookRequestType` 
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

<details><summary><code>client.Webhooks.CountWebhooks() -> *schematichq.CountWebhooksResponse</code></summary>
<dl>
<dd>

#### 🔌 Usage

<dl>
<dd>

<dl>
<dd>

```go
request := &schematichq.CountWebhooksRequest{
    Q: schematichq.String(
        "q",
    ),
    Limit: schematichq.Int64(
        int64(1000000),
    ),
    Offset: schematichq.Int64(
        int64(1000000),
    ),
}
_, err := client.Webhooks.CountWebhooks(
    context.TODO(),
    request,
)
if err != nil {
    return err
}
```
</dd>
</dl>
</dd>
</dl>

#### ⚙️ Parameters

<dl>
<dd>

<dl>
<dd>

**q:** `*string` 
    
</dd>
</dl>

<dl>
<dd>

**limit:** `*int64` — Page limit (default 100)
    
</dd>
</dl>

<dl>
<dd>

**offset:** `*int64` — Page offset (default 0)
    
</dd>
</dl>
</dd>
</dl>


</dd>
</dl>
</details>

