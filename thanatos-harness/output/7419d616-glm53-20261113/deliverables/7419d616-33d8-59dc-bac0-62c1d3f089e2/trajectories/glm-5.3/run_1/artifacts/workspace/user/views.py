"""The account routes."""

from __future__ import annotations

from app import (
    exceptions, mail, permissions, query, security, settings, translation,
    wire,
)
from app.authentication import CookieTokenAuthentication, TokenAuthentication
from app.generics import CreateAPIView, GenericAPIView, RetrieveUpdateAPIView
from core.models import ActivationCode, Token, User
from user import serializers


class CreateUserView(CreateAPIView):
    """Register an account, inactive and unprivileged."""

    queryset = User
    serializer_class = serializers.UserSerializer

    def perform_create(self, serializer):
        """Record an activation code and queue the welcome mail."""
        user = serializer.save()
        session = self.request.session
        activation = ActivationCode.create_activation_code(session, user)
        try:
            mail.send_mail(
                translation.gettext('welcome_to_www'),
                translation.gettext('welcome_to_www_message').format(
                    link='%s/register/activate/%s' % (
                        settings.SITE_URL, activation.code),
                    expires_at=activation.expires_at.strftime(
                        '%d/%m/%Y %H:%M'),
                ),
                settings.DEFAULT_FROM_EMAIL,
                [user.email],
                fail_silently=False,
            )
        except mail.SMTPException as error:
            return wire.json_response(
                {'error': translation.gettext('error_sending_email'),
                 'detail': str(error)},
                status=wire.HTTP_500_INTERNAL_SERVER_ERROR,
            )


class CreateTokenView(GenericAPIView):
    """Mint the caller's auth token, one per account."""

    queryset = Token
    serializer_class = serializers.AuthTokenSerializer
    authentication_classes = ()
    permission_classes = ()
    parser_classes = (
        'app.parsers.FormParser', 'app.parsers.MultiPartParser',
        'app.parsers.JSONParser',
    )

    def post(self, request, **kwargs):
        """The token of the account the credentials name."""
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)
        user = serializer.validated_data['user']
        token = Token.get_or_create(request.session, user)
        return wire.json_response({'token': token.key})


class ManageUserView(RetrieveUpdateAPIView):
    """The caller's own account."""

    queryset = User
    serializer_class = serializers.UserSerializer
    authentication_classes = (TokenAuthentication, CookieTokenAuthentication)
    permission_classes = (permissions.IsAuthenticated,)

    def get_object(self):
        """The account the caller is signed in as."""
        return self.request.user


class ActivateUserView(GenericAPIView):
    """Activate an account through the code it was mailed."""

    def get(self, request, code):
        """Activate the account once, refusing a spent or unknown code."""
        session = request.session
        try:
            activation = query.get_row(
                session, ActivationCode, code=code, is_used=False)
        except exceptions.ObjectDoesNotExist:
            return wire.json_response(
                {'error': translation.gettext('activation_code_is_invalid')},
                status=wire.HTTP_400_BAD_REQUEST,
            )

        if activation.is_expired:
            return wire.json_response(
                {'error': translation.gettext('activation_code_is_expired')},
                status=wire.HTTP_400_BAD_REQUEST,
            )

        user = activation.user
        user.is_active = True
        user.save(session)

        activation.is_used = True
        activation.save(session)

        return wire.json_response(
            {'message': translation.gettext('account_activated_successfully')}
        )


class ResendActivationView(GenericAPIView):
    """Mail a fresh activation code to an inactive account."""

    serializer_class = serializers.ResendActivationSerializer

    def post(self, request, **kwargs):
        """Retire the previous codes and queue a fresh one."""
        session = request.session
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        email = serializer.validated_data['email']

        try:
            user = query.get_row(session, User, email=email, is_active=False)
            activation = ActivationCode.create_activation_code(session, user)

            mail.send_mail(
                translation.gettext('new_activation_code_title'),
                translation.gettext('new_activation_code_message').format(
                    link='%s/register/activate/%s' % (
                        settings.SITE_URL, activation.code),
                    expires_at=activation.expires_at.strftime(
                        '%d/%m/%Y %H:%M'),
                ),
                settings.DEFAULT_FROM_EMAIL,
                [user.email],
                fail_silently=False,
            )

            return wire.json_response(
                {'message': translation.gettext('new_activation_code_sent')}
            )
        except exceptions.ObjectDoesNotExist:
            return wire.json_response(
                {'error': translation.gettext(
                    'user_not_found_with_active_code')},
                status=wire.HTTP_400_BAD_REQUEST,
            )
        except mail.SMTPException as error:
            return wire.json_response(
                {'error': translation.gettext('error_sending_email'),
                 'detail': str(error)},
                status=wire.HTTP_500_INTERNAL_SERVER_ERROR,
            )


class PasswordResetView(GenericAPIView):
    """Mail a reset link to a known address."""

    serializer_class = serializers.PasswordResetSerializer

    def post(self, request, **kwargs):
        """Queue the mail carrying the reset link."""
        session = request.session
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        email = serializer.validated_data['email']
        user = query.get_row(session, User, email=email)

        token = security.default_token_generator.make_token(user)
        uidb64 = security.urlsafe_base64_encode(str(user.pk).encode())

        try:
            reset_url = '%s/forgot-password/%s/%s' % (
                settings.SITE_URL, uidb64, token)
            mail.send_mail(
                translation.gettext('password_reset_title'),
                translation.gettext('password_reset_message').format(
                    link=reset_url),
                settings.DEFAULT_FROM_EMAIL,
                [email],
                fail_silently=False,
            )
        except mail.SMTPException as error:
            return wire.json_response(
                {'error': translation.gettext('error_sending_email'),
                 'detail': str(error)},
                status=wire.HTTP_500_INTERNAL_SERVER_ERROR,
            )

        return wire.json_response({
            'message': translation.gettext(
                'password_reset_success_message_link_sent'),
        })


class PasswordResetConfirmView(GenericAPIView):
    """Confirm a reset link and set the new password."""

    serializer_class = serializers.PasswordResetConfirmSerializer

    def get(self, request, uidb64, token):
        """Report whether the link still verifies.

        The handler requires the two arguments the link carries, so the
        registration the route names answers with the failure the bare path
        raises rather than a routed response.
        """
        session = request.session
        try:
            uid = security.force_str(
                security.urlsafe_base64_decode(uidb64))
            user = query.get_row(session, User, pk=uid)

            if not security.default_token_generator.check_token(user, token):
                return wire.json_response(
                    {'error': translation.gettext(
                        'invalid_token_or_expired')},
                    status=wire.HTTP_400_BAD_REQUEST,
                )

            return wire.json_response({'valid': True})
        except (TypeError, ValueError, exceptions.ObjectDoesNotExist):
            return wire.json_response(
                {'error': translation.gettext('invalid_link')},
                status=wire.HTTP_400_BAD_REQUEST,
            )

    def post(self, request):
        """Set the password the link confirms.

        The handler takes no route arguments, so the registration the parts
        split off fails exactly as the bare one did not.
        """
        session = request.session
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        user = serializer.validated_data['user']
        password = serializer.validated_data['password']

        user.set_password(password)
        user.save(session)

        return wire.json_response(
            {'message': translation.gettext('password_reset_success_message')}
        )
