# Feature Specification: 注册与多方式登录

**Feature Branch**: `004-register-login-auth`

**Created**: 2026-06-13

**Status**: Draft

**Input**: User description: "/speckit-specify 做一下注册登录功能吧，注册支持手机号、邮箱注册，可以设置用户名，密码等信息，登录支持用户名+密码、邮箱+验证码或手机号+验证码的登录方式，默认是用户名+密码登录，登录注册页面要求美观，和个人电子博物馆这个主题契合"

## Clarifications

### Session 2026-06-13

- Q: 注册时联系方式校验策略 → A: 注册提交后，必须先通过对应手机号/邮箱验证码校验，再创建账号。
- Q: 账号与联系方式绑定范围 → A: 一个账号可同时绑定手机号和邮箱；注册时至少绑定一种，后续可补充绑定另一种。
- Q: 密码登录失败防护策略 → A: 连续失败达到阈值后短时锁定账号密码登录（例如 15 分钟）。
- Q: 验证码有效期与重发冷却 → A: 验证码有效期 5 分钟，重发冷却 60 秒。
- Q: 注册成功后的默认去向 → A: 注册成功后自动登录并进入登录后首页。

## User Scenarios & Testing *(mandatory)*

### User Story 1 - 新用户完成注册 (Priority: P1)

作为首次访问的用户，我可以通过手机号或邮箱创建账号，并设置用户名和密码，成功进入可登录状态。

**Why this priority**: 没有注册能力就无法形成可用账号体系，后续登录方式也无法发挥价值。

**Independent Test**: 在全新环境下仅实现注册流程时，用户可独立完成手机号注册或邮箱注册，并得到明确成功反馈。

**Acceptance Scenarios**:

1. **Given** 用户未注册且选择手机号注册，**When** 用户填写手机号、用户名、密码并通过手机号验证码校验后提交，**Then** 系统创建账号并提示注册成功。
2. **Given** 用户未注册且选择邮箱注册，**When** 用户填写邮箱、用户名、密码并通过邮箱验证码校验后提交，**Then** 系统创建账号并提示注册成功。
3. **Given** 用户输入已被占用的用户名、手机号或邮箱，**When** 用户提交注册，**Then** 系统阻止注册并明确提示冲突项。
4. **Given** 用户完成注册且校验通过，**When** 注册流程结束，**Then** 系统自动建立登录状态并跳转到登录后首页。

---

### User Story 2 - 默认账号密码登录 (Priority: P1)

作为回访用户，我打开登录页后默认看到“用户名+密码”登录方式，并可直接完成登录。

**Why this priority**: 这是用户指定的默认登录入口，也是认知负担最低、最稳定的基础路径。

**Independent Test**: 在不实现验证码登录的情况下，用户仍可通过用户名和密码独立完成登录。

**Acceptance Scenarios**:

1. **Given** 用户已注册并访问登录页，**When** 页面初次加载，**Then** 默认选中“用户名+密码”登录方式。
2. **Given** 用户输入正确的用户名和密码，**When** 用户提交登录，**Then** 系统登录成功并进入登录后状态。
3. **Given** 用户输入错误的用户名或密码，**When** 用户提交登录，**Then** 系统拒绝登录并显示可理解的错误提示。

---

### User Story 3 - 验证码快捷登录与主题化体验 (Priority: P2)

作为希望快速登录的用户，我可以切换到邮箱验证码或手机号验证码登录，并获得与“个人电子博物馆”主题一致、视觉美观的登录注册体验。

**Why this priority**: 验证码登录增强便捷性和容错性；主题化视觉提升品牌一致性与整体体验。

**Independent Test**: 在已有账号体系下，用户仅通过验证码登录路径即可完成登录，并能感知统一的页面视觉风格。

**Acceptance Scenarios**:

1. **Given** 用户切换到邮箱验证码登录，**When** 用户输入邮箱并通过验证码校验，**Then** 系统完成登录。
2. **Given** 用户切换到手机号验证码登录，**When** 用户输入手机号并通过验证码校验，**Then** 系统完成登录。
3. **Given** 用户在登录与注册页面之间切换，**When** 页面渲染完成，**Then** 关键视觉元素与文案风格保持电子博物馆主题一致。

---

### Edge Cases

- 用户请求验证码后在有效期外提交验证码时，系统应提示验证码失效并允许重新获取。
- 用户短时间内多次请求验证码时，系统应限制频率并给出明确等待提示。
- 用户在验证码方式和密码方式间频繁切换时，系统应保持输入状态可预期且不误提交。
- 用户注册时用户名包含非法字符或长度超限时，系统应在提交前后都提供一致规则提示。
- 用户输入存在前后空格或大小写差异时，系统应按既定规则规范化处理并返回一致结果。
- 用户在短时锁定期间继续尝试用户名+密码登录时，系统应拒绝并明确提示剩余锁定时间。

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST support account registration via either mobile phone number or email address.
- **FR-002**: System MUST require username and password during registration regardless of registration channel.
- **FR-013**: System MUST require successful verification of the selected registration channel (mobile phone or email) before account creation is completed.
- **FR-003**: System MUST enforce uniqueness for username, mobile phone number, and email address across accounts.
- **FR-014**: System MUST allow a single account to bind both mobile phone number and email address, with at least one contact method present at all times.
- **FR-015**: System MUST temporarily lock username + password login for an account after a defined threshold of consecutive failed password attempts, and MUST provide clear lockout feedback.
- **FR-016**: System MUST automatically sign in users and redirect them to the authenticated home experience immediately after successful registration.
- **FR-004**: System MUST provide username + password login and set it as the default selected login method on initial login page load.
- **FR-005**: System MUST provide email + verification code login.
- **FR-006**: System MUST provide mobile phone + verification code login.
- **FR-007**: System MUST validate verification codes by channel, account identity, and a 5-minute validity window before granting access.
- **FR-008**: System MUST clearly surface failure reasons for login and registration attempts in user-friendly language.
- **FR-009**: Users MUST be able to switch among all supported login methods without leaving the login page.
- **FR-010**: System MUST keep login and registration experiences visually consistent with the personal digital museum theme.
- **FR-011**: System MUST present responsive and accessible page layouts so users can complete registration and login on common desktop and mobile viewports.
- **FR-012**: System MUST protect account access flows from abusive repeated attempts through visible rate-limit feedback, including a 60-second resend cooldown for verification code requests.

### Key Entities *(include if feature involves data)*

- **User Account**: Represents a registered user identity with username, password credential, and one or both contact identifiers (mobile phone and email), where at least one identifier is always bound.
- **Verification Challenge**: Represents a one-time login verification request bound to a specific channel (email or mobile phone), recipient, issue time, expiry time, and validation status.
- **Authentication Session**: Represents a successful login state bound to a user account and lifecycle metadata used to keep the user signed in.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: At least 90% of new users can complete registration within 2 minutes on their first attempt.
- **SC-002**: At least 95% of users with valid credentials can complete login within 60 seconds across all supported login methods.
- **SC-003**: At least 95% of verification-code login attempts receive a usable code within 30 seconds.
- **SC-004**: In usability checks, at least 85% of participants rate login/register visual consistency with the digital museum theme as 4/5 or higher.

## Assumptions

- 产品范围仅覆盖注册与登录，不包含忘记密码、第三方登录或账号注销流程。
- 目标用户已具备可接收短信或邮件验证码的有效联系方式。
- 注册成功后的默认目标页为登录后首页。
- 主题视觉规范已有可复用设计资产，可用于登录与注册页面的一致化表达。

## Constitution Alignment *(mandatory)*

- **Backend Impact**: 需要新增或扩展账号注册、凭证校验、验证码校验相关接口与领域逻辑，保持 Go 1.23 兼容。
- **Frontend Impact**: 需要新增或改造登录/注册页面与表单交互，使用 React 18+ 与 TypeScript 实现多方式登录体验。
- **Quality Gates**: 后端需通过 Go 测试；前端需通过 TypeScript 类型检查、lint 与相关 UI/交互测试；整体变更需通过仓库既有 CI。
- **Branch Strategy**: Feature MUST use a newly created branch; direct commits to `main`/`master` are prohibited.
