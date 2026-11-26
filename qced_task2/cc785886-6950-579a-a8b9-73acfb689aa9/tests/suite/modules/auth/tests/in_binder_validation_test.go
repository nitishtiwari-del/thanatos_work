package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authDto "github.com/Caknoooo/go-gin-clean-starter/modules/auth/dto"
	authValidation "github.com/Caknoooo/go-gin-clean-starter/modules/auth/validation"
	userDto "github.com/Caknoooo/go-gin-clean-starter/modules/user/dto"
	userValidation "github.com/Caknoooo/go-gin-clean-starter/modules/user/validation"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/binding"
	"github.com/stretchr/testify/require"
)

// Validation in this project happens inside the binder, not in the validation
// packages that look as though they own it.
//
// The binder's validator is told to read the struct tag named "binding", which
// is the tag the request types actually carry, so decoding a body also enforces
// its rules and reports them in the validator library's own sentence form. The
// two standalone validation types construct a validator left on its default tag
// name, which no request type uses, so every one of their methods accepts
// everything. Both halves are observable and both are preserved here.

// bindJSON decodes a JSON body into obj through the binder and returns the
// error text, or the empty string when the binder accepted the body.
func bindJSON(t *testing.T, body string, obj any) string {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	if err := binding.ShouldBind(request, obj); err != nil {
		return err.Error()
	}
	return ""
}

func createReq(t *testing.T, body string) string {
	t.Helper()
	var obj userDto.UserCreateRequest
	return bindJSON(t, body, &obj)
}

// --- the rules the creation request declares ---

func TestInBinder_AWellFormedCreationBodyIsAccepted(t *testing.T) {
	require.Empty(t, createReq(t, `{"name":"ab","email":"a@b.co","password":"12345678"}`))
}

func TestInBinder_AMissingNameIsRejected(t *testing.T) {
	require.Contains(t, createReq(t, `{"email":"a@b.co","password":"12345678"}`), "'Name'")
}

func TestInBinder_AMissingNameNamesTheRequiredRule(t *testing.T) {
	require.Contains(t, createReq(t, `{"email":"a@b.co","password":"12345678"}`), "failed on the 'required' tag")
}

func TestInBinder_TheErrorNamesTheStructAndTheField(t *testing.T) {
	require.Equal(t,
		"Key: 'UserCreateRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag",
		createReq(t, `{"email":"a@b.co","password":"12345678"}`))
}

func TestInBinder_AnEmptyNameIsTreatedAsMissing(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"","email":"a@b.co","password":"12345678"}`),
		"failed on the 'required' tag")
}

func TestInBinder_AOneCharacterNameFailsTheLowerBound(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"a","email":"a@b.co","password":"12345678"}`),
		"'Name' failed on the 'min' tag")
}

func TestInBinder_ATwoCharacterNameMeetsTheLowerBound(t *testing.T) {
	require.Empty(t, createReq(t, `{"name":"ab","email":"a@b.co","password":"12345678"}`))
}

func TestInBinder_AHundredCharacterNameMeetsTheUpperBound(t *testing.T) {
	require.Empty(t, createReq(t,
		`{"name":"`+strings.Repeat("a", 100)+`","email":"a@b.co","password":"12345678"}`))
}

func TestInBinder_AnOverlongNameFailsTheUpperBound(t *testing.T) {
	require.Contains(t, createReq(t,
		`{"name":"`+strings.Repeat("a", 101)+`","email":"a@b.co","password":"12345678"}`),
		"'Name' failed on the 'max' tag")
}

func TestInBinder_AMissingEmailIsRejected(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"ab","password":"12345678"}`),
		"'UserCreateRequest.Email'")
}

func TestInBinder_AMalformedEmailNamesTheEmailRule(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"ab","email":"nope","password":"12345678"}`),
		"'Email' failed on the 'email' tag")
}

func TestInBinder_AnEmailWithoutADomainIsRejected(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"ab","email":"a@","password":"12345678"}`),
		"'Email' failed on the 'email' tag")
}

func TestInBinder_AnEmailWithoutALocalPartIsRejected(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"ab","email":"@b.co","password":"12345678"}`),
		"'Email' failed on the 'email' tag")
}

func TestInBinder_AnEmptyEmailIsTreatedAsMissing(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"ab","email":"","password":"12345678"}`),
		"'Email' failed on the 'required' tag")
}

func TestInBinder_AMissingPasswordIsRejected(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"ab","email":"a@b.co"}`),
		"'UserCreateRequest.Password'")
}

func TestInBinder_AShortPasswordFailsTheLowerBound(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"ab","email":"a@b.co","password":"short"}`),
		"'Password' failed on the 'min' tag")
}

func TestInBinder_AnEightCharacterPasswordIsAccepted(t *testing.T) {
	require.Empty(t, createReq(t, `{"name":"ab","email":"a@b.co","password":"12345678"}`))
}

func TestInBinder_ASevenCharacterPasswordIsRefused(t *testing.T) {
	require.Contains(t, createReq(t, `{"name":"ab","email":"a@b.co","password":"1234567"}`),
		"'Password' failed on the 'min' tag")
}

func TestInBinder_ThePasswordHasNoUpperBound(t *testing.T) {
	require.Empty(t, createReq(t,
		`{"name":"ab","email":"a@b.co","password":"`+strings.Repeat("x", 500)+`"}`))
}

// --- the optional field, which is only checked when it is present ---

func TestInBinder_AnAbsentTelephoneIsAccepted(t *testing.T) {
	require.Empty(t, createReq(t, `{"name":"ab","email":"a@b.co","password":"12345678"}`))
}

func TestInBinder_AnEmptyTelephoneIsAccepted(t *testing.T) {
	require.Empty(t, createReq(t,
		`{"name":"ab","email":"a@b.co","password":"12345678","telp_number":""}`),
		"the optional rule skips the remaining rules for an empty value")
}

func TestInBinder_AShortTelephoneIsRejectedWhenPresent(t *testing.T) {
	require.Contains(t, createReq(t,
		`{"name":"ab","email":"a@b.co","password":"12345678","telp_number":"123"}`),
		"'TelpNumber' failed on the 'min' tag")
}

func TestInBinder_AnEightDigitTelephoneIsAccepted(t *testing.T) {
	require.Empty(t, createReq(t,
		`{"name":"ab","email":"a@b.co","password":"12345678","telp_number":"12345678"}`))
}

func TestInBinder_ATwentyDigitTelephoneIsAccepted(t *testing.T) {
	require.Empty(t, createReq(t,
		`{"name":"ab","email":"a@b.co","password":"12345678","telp_number":"`+strings.Repeat("1", 20)+`"}`))
}

func TestInBinder_AnOverlongTelephoneIsRejected(t *testing.T) {
	require.Contains(t, createReq(t,
		`{"name":"ab","email":"a@b.co","password":"12345678","telp_number":"`+strings.Repeat("1", 21)+`"}`),
		"'TelpNumber' failed on the 'max' tag")
}

func TestInBinder_TheTelephoneRuleDoesNotRequireDigits(t *testing.T) {
	require.Empty(t, createReq(t,
		`{"name":"ab","email":"a@b.co","password":"12345678","telp_number":"not-a-number"}`),
		"only the length is constrained by the declared rules")
}

// --- several failures at once ---

func TestInBinder_AnEmptyBodyFailsEveryRequiredField(t *testing.T) {
	text := createReq(t, `{}`)
	require.Contains(t, text, "'Name'")
	require.Contains(t, text, "'Email'")
	require.Contains(t, text, "'Password'")
}

func TestInBinder_FailuresAreJoinedByNewlines(t *testing.T) {
	require.Equal(t, 2, strings.Count(createReq(t, `{}`), "\n"),
		"three failures are reported as three lines")
}

func TestInBinder_FailuresFollowTheFieldDeclarationOrder(t *testing.T) {
	text := createReq(t, `{}`)
	require.Less(t, strings.Index(text, "'Name'"), strings.Index(text, "'Email'"))
	require.Less(t, strings.Index(text, "'Email'"), strings.Index(text, "'Password'"))
}

func TestInBinder_TheOptionalFieldIsAbsentFromTheReport(t *testing.T) {
	require.NotContains(t, createReq(t, `{}`), "TelpNumber")
}

func TestInBinder_ASliceBodyPrefixesEachElement(t *testing.T) {
	var objs []userDto.UserLoginRequest
	text := bindJSON(t, `[{},{"email":"a@b.co","password":"x"}]`, &objs)
	require.Contains(t, text, "[0]: ")
}

func TestInBinder_ASliceBodyOnlyReportsTheFailingElements(t *testing.T) {
	var objs []userDto.UserLoginRequest
	text := bindJSON(t, `[{},{"email":"a@b.co","password":"x"}]`, &objs)
	require.NotContains(t, text, "[1]: ")
}

// --- the rules the other request types declare ---

func TestInBinder_TheLoginRequestRequiresBothFields(t *testing.T) {
	var obj userDto.UserLoginRequest
	text := bindJSON(t, `{}`, &obj)
	require.Contains(t, text, "'UserLoginRequest.Email'")
	require.Contains(t, text, "'UserLoginRequest.Password'")
}

func TestInBinder_TheLoginRequestDoesNotCheckTheEmailShape(t *testing.T) {
	var obj userDto.UserLoginRequest
	require.Empty(t, bindJSON(t, `{"email":"nope","password":"x"}`, &obj),
		"login declares only that the field is present")
}

func TestInBinder_TheLoginRequestDoesNotCheckThePasswordLength(t *testing.T) {
	var obj userDto.UserLoginRequest
	require.Empty(t, bindJSON(t, `{"email":"a@b.co","password":"x"}`, &obj))
}

func TestInBinder_TheRefreshRequestRequiresItsToken(t *testing.T) {
	var obj authDto.RefreshTokenRequest
	require.Contains(t, bindJSON(t, `{}`, &obj), "'RefreshTokenRequest.RefreshToken'")
}

func TestInBinder_TheUpdateRequestAcceptsAnEmptyBody(t *testing.T) {
	var obj userDto.UserUpdateRequest
	require.Empty(t, bindJSON(t, `{}`, &obj), "every field on the update request is optional")
}

func TestInBinder_TheUpdateRequestStillChecksAPresentEmail(t *testing.T) {
	var obj userDto.UserUpdateRequest
	require.Contains(t, bindJSON(t, `{"email":"nope"}`, &obj), "'Email' failed on the 'email' tag")
}

func TestInBinder_TheUpdateRequestStillChecksAPresentName(t *testing.T) {
	var obj userDto.UserUpdateRequest
	require.Contains(t, bindJSON(t, `{"name":"a"}`, &obj), "'Name' failed on the 'min' tag")
}

func TestInBinder_TheVerifyEmailRequestRequiresItsToken(t *testing.T) {
	var obj userDto.VerifyEmailRequest
	require.Contains(t, bindJSON(t, `{}`, &obj), "'VerifyEmailRequest.Token'")
}

func TestInBinder_TheSendVerificationRequestRequiresItsAddress(t *testing.T) {
	var obj userDto.SendVerificationEmailRequest
	require.Contains(t, bindJSON(t, `{}`, &obj), "'SendVerificationEmailRequest.Email'")
}

// --- the standalone validators, which enforce nothing ---

func TestInBinder_TheUserValidatorAcceptsAnEmptyCreationRequest(t *testing.T) {
	require.NoError(t, userValidation.NewUserValidation().
		ValidateUserCreateRequest(userDto.UserCreateRequest{}),
		"this validator reads a tag name the request types do not carry")
}

func TestInBinder_TheUserValidatorAcceptsAnEmptyUpdateRequest(t *testing.T) {
	require.NoError(t, userValidation.NewUserValidation().
		ValidateUserUpdateRequest(userDto.UserUpdateRequest{}))
}

func TestInBinder_TheUserValidatorAcceptsAMalformedAddress(t *testing.T) {
	require.NoError(t, userValidation.NewUserValidation().
		ValidateUserCreateRequest(userDto.UserCreateRequest{Email: "nope"}))
}

func TestInBinder_TheAuthValidatorAcceptsAnEmptyRegistration(t *testing.T) {
	require.NoError(t, authValidation.NewAuthValidation().
		ValidateRegisterRequest(userDto.UserCreateRequest{}))
}

func TestInBinder_TheAuthValidatorAcceptsAnEmptyLogin(t *testing.T) {
	require.NoError(t, authValidation.NewAuthValidation().
		ValidateLoginRequest(userDto.UserLoginRequest{}))
}

func TestInBinder_TheAuthValidatorAcceptsAnEmptyRefresh(t *testing.T) {
	require.NoError(t, authValidation.NewAuthValidation().
		ValidateRefreshTokenRequest(authDto.RefreshTokenRequest{}))
}

func TestInBinder_TheAuthValidatorAcceptsAnEmptyPasswordReset(t *testing.T) {
	require.NoError(t, authValidation.NewAuthValidation().
		ValidateResetPasswordRequest(authDto.ResetPasswordRequest{}))
}

func TestInBinder_TheAuthValidatorAcceptsAnEmptySendPasswordReset(t *testing.T) {
	require.NoError(t, authValidation.NewAuthValidation().
		ValidateSendPasswordResetRequest(authDto.SendPasswordResetRequest{}))
}

func TestInBinder_TheAuthValidatorAcceptsAnEmptyVerifyEmail(t *testing.T) {
	require.NoError(t, authValidation.NewAuthValidation().
		ValidateVerifyEmailRequest(userDto.VerifyEmailRequest{}))
}

func TestInBinder_TheAuthValidatorAcceptsAnEmptySendVerification(t *testing.T) {
	require.NoError(t, authValidation.NewAuthValidation().
		ValidateSendVerificationEmailRequest(userDto.SendVerificationEmailRequest{}))
}

func TestInBinder_TheTwoHalvesDisagreeOnTheSameValue(t *testing.T) {
	empty := userDto.UserCreateRequest{}
	require.NoError(t, userValidation.NewUserValidation().ValidateUserCreateRequest(empty),
		"the standalone validator accepts it")
	require.NotEmpty(t, createReq(t, `{}`),
		"the binder, reading the same struct, refuses it")
}
