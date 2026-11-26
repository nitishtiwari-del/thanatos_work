"""The views of the users of the site."""
from smtplib import SMTPException

from app.api.authentication import TokenAuthentication
from app.api.parsers import FormParser, JSONParser, MultiPartParser
from app.api.permissions import IsAuthenticated
from app.api.response import Response
from app.api.status import (HTTP_200_OK, HTTP_400_BAD_REQUEST,
                            HTTP_500_INTERNAL_SERVER_ERROR)
from app.api.views import (CreateAPIView, GenericAPIView,
                           RetrieveUpdateAPIView)
from app.authentication import CookieTokenAuthentication
from app.i18n import gettext
from app.mail import send_mail
from core.models import ActivationCode, Token
from core.tokens import default_token_generator, force_bytes
from core.tokens import urlsafe_base64_encode

from user.serializers import (AuthTokenSerializer, PasswordResetConfirmSerializer,
                              PasswordResetSerializer, ResendActivationSerializer,
                              UserSerializer)
from core.models import get_user_model

User = get_user_model()


class CreateUserView(CreateAPIView):
    """The user a request signs up as."""

    serializer_class = UserSerializer

    def perform_create(self, serializer):
        """Save the user and send it the code it activates its account with."""
        from flask import current_app

        user = serializer.save()
        activation = ActivationCode.create_activation_code(user)
        try:
            send_mail(
                gettext('welcome_to_www'),
                gettext('welcome_to_www_message').format(
                    link='{}/register/activate/{}'.format(
                        current_app.config['SITE_URL'], activation.code),
                    expires_at=activation.expires_at.strftime('%d/%m/%Y %H:%M')
                ),
                current_app.config['DEFAULT_FROM_EMAIL'],
                [user.email],
                fail_silently=False,
            )
        except SMTPException as exc:
            return Response(
                {'error': gettext('error_sending_email'), 'detail': str(exc)},
                status=HTTP_500_INTERNAL_SERVER_ERROR)


class CreateTokenView(GenericAPIView):
    """The token a user authenticates its requests with."""

    serializer_class = AuthTokenSerializer
    parser_classes = (FormParser, MultiPartParser, JSONParser)
    permission_classes = ()

    def post(self, request, *args, **kwargs):
        """Answer with the token of the credentials of the request."""
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)
        user = serializer.validated_data['user']

        token, _created = Token.get_or_create(user=user)
        return Response({'token': token.key}, status=HTTP_200_OK)


class ManageUserView(RetrieveUpdateAPIView):
    """The profile of the user a request is authenticated as."""

    serializer_class = UserSerializer
    authentication_classes = (TokenAuthentication, CookieTokenAuthentication)
    permission_classes = (IsAuthenticated,)

    def get_object(self):
        """Return the user the request is authenticated as."""
        return self.request.user


class ActivateUserView(GenericAPIView):
    """The code a user activates its account with."""

    def get(self, request, code):
        """Activate the account of the code of the request."""
        try:
            activation = ActivationCode.objects.get(
                code=code,
                is_used=False,
            )

            if activation.is_expired:
                return Response(
                    {'error': gettext('activation_code_is_expired')},
                    status=HTTP_400_BAD_REQUEST,
                )

            user = activation.user
            user.is_active = True
            user.save()

            activation.is_used = True
            activation.save()

            return Response(
                {'message': gettext('account_activated_successfully')},
                status=HTTP_200_OK,
            )

        except ActivationCode.DoesNotExist:
            return Response(
                {'error': gettext('activation_code_is_invalid')},
                status=HTTP_400_BAD_REQUEST,
            )


class ResendActivationView(GenericAPIView):
    """The code a user asks to be sent again."""

    serializer_class = ResendActivationSerializer

    def post(self, request):
        """Send the user a new activation code."""
        from flask import current_app

        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        email = serializer.validated_data['email']

        try:
            user = User.objects.get(email=email, is_active=False)
            activation = ActivationCode.create_activation_code(user)

            send_mail(
                gettext('new_activation_code_title'),
                gettext('new_activation_code_message').format(
                    link='{}/register/activate/{}'.format(
                        current_app.config['SITE_URL'], activation.code),
                    expires_at=activation.expires_at.strftime('%d/%m/%Y %H:%M')
                ),
                current_app.config['DEFAULT_FROM_EMAIL'],
                [user.email],
                fail_silently=False,
            )

            return Response(
                {'message': gettext('new_activation_code_sent')},
                status=HTTP_200_OK,
            )

        except User.DoesNotExist:
            return Response(
                {'error': gettext('user_not_found_with_active_code')},
                status=HTTP_400_BAD_REQUEST,
            )
        except SMTPException as exc:
            return Response(
                {'error': gettext('error_sending_email'), 'detail': str(exc)},
                status=HTTP_500_INTERNAL_SERVER_ERROR,
            )


class PasswordResetView(GenericAPIView):
    """The email address a password is reset for."""

    serializer_class = PasswordResetSerializer

    def post(self, request):
        """Send the user the link it resets its password with."""
        from flask import current_app

        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        email = serializer.validated_data['email']
        user = User.objects.get(email=email)

        token = default_token_generator.make_token(user)
        uidb64 = urlsafe_base64_encode(force_bytes(user.pk))

        try:
            reset_url = '{}/forgot-password/{}/{}'.format(
                current_app.config['SITE_URL'], uidb64, token)
            send_mail(
                gettext('password_reset_title'),
                gettext('password_reset_message').format(link=reset_url),
                current_app.config['DEFAULT_FROM_EMAIL'],
                [email],
                fail_silently=False,
            )
        except SMTPException as exc:
            return Response(
                {'error': gettext('error_sending_email'), 'detail': str(exc)},
                status=HTTP_500_INTERNAL_SERVER_ERROR,
            )

        return Response({
            'message': gettext('password_reset_success_message_link_sent'),
        })


class PasswordResetConfirmView(GenericAPIView):
    """The new password a reset link asks for."""

    serializer_class = PasswordResetConfirmSerializer

    def get(self, request, uidb64, token):
        """Answer whether the link of the request resets a password."""
        try:
            from core.tokens import force_str as _force_str
            from core.tokens import urlsafe_base64_decode

            uid = _force_str(urlsafe_base64_decode(uidb64))
            user = User.objects.get(pk=uid)

            if not default_token_generator.check_token(user, token):
                return Response(
                    {'error': gettext('invalid_token_or_expired')},
                    status=HTTP_400_BAD_REQUEST,
                )

            return Response({'valid': True})

        except (TypeError, ValueError, User.DoesNotExist):
            return Response(
                {'error': gettext('invalid_link')},
                status=HTTP_400_BAD_REQUEST,
            )

    def post(self, request):
        """Set the password the request resets the account with."""
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        user = serializer.validated_data['user']
        password = serializer.validated_data['password']

        user.set_password(password)
        user.save()

        return Response({
            'message': gettext('password_reset_success_message'),
        })
