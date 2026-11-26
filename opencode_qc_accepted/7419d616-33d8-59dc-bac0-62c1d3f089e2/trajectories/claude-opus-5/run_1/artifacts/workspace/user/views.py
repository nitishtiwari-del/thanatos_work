
from smtplib import SMTPException
from typing import Any

from sqlalchemy import select

from app import views, wire
from app.authentication import CookieTokenAuthentication, TokenAuthentication
from app import settings
from app.mail import send_mail
from app.permissions import IsAuthenticated
from app.security import default_token_generator, urlsafe_base64_decode, \
    urlsafe_base64_encode
from app.translation import gettext_lazy as _
from app.wire import Response

from core.models import ActivationCode, Token, User

from user.serializers import UserSerializer, AuthTokenSerializer, \
    PasswordResetSerializer, PasswordResetConfirmSerializer, \
    ResendActivationSerializer


class CreateUserView(views.GenericAPIView, views.CreateModelMixin):
    """Open an account."""

    model = User
    serializer_class = UserSerializer

    def post(self, request: Any, *args: Any, **kwargs: Any) -> Response:
        return self.create(request, *args, **kwargs)

    def perform_create(self, serializer: Any) -> None:
        user = serializer.save()
        activation = ActivationCode.create_activation_code(
            self.request.db, user)
        try:
            send_mail(
                _('welcome_to_www'),
                _('welcome_to_www_message').format(
                    link=(f'{settings.SITE_URL}/register/activate/'
                          f'{activation.code}'),
                    expires_at=activation.expires_at.strftime("%d/%m/%Y %H:%M")
                ),
                settings.DEFAULT_FROM_EMAIL,
                [user.email],
                fail_silently=False,
            )
        except SMTPException as e:
            return Response(
                {'error': _('error_sending_email'), 'detail': str(e)},
                status=wire.HTTP_500_INTERNAL_SERVER_ERROR
            )


class CreateTokenView(views.GenericAPIView):
    """Hand out the auth token of an account."""

    serializer_class = AuthTokenSerializer

    def post(self, request: Any, *args: Any, **kwargs: Any) -> Response:
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)
        user = serializer.validated_data['user']
        token, created = Token.get_or_create(request.db, user)
        return Response({'token': token.key})


class ManageUserView(views.GenericAPIView, views.RetrieveModelMixin,
                     views.UpdateModelMixin):
    """The account of the caller."""

    model = User
    serializer_class = UserSerializer
    authentication_classes = (TokenAuthentication,
                              CookieTokenAuthentication)
    permission_classes = (IsAuthenticated,)

    def get(self, request: Any, *args: Any, **kwargs: Any) -> Response:
        return self.retrieve(request, *args, **kwargs)

    def put(self, request: Any, *args: Any, **kwargs: Any) -> Response:
        return self.update(request, *args, **kwargs)

    def patch(self, request: Any, *args: Any, **kwargs: Any) -> Response:
        return self.partial_update(request, *args, **kwargs)

    def get_object(self) -> User:
        return self.request.user


class ActivateUserView(views.GenericAPIView):
    """Activate an account by the code that was mailed to it."""

    def get(self, request: Any, code: Any) -> Response:
        activation = request.db.scalars(
            select(ActivationCode).where(
                ActivationCode.code == code,
                ActivationCode.is_used.is_(False),
            )
        ).first()

        if activation is None:
            return Response(
                {'error': _('activation_code_is_invalid')},
                status=wire.HTTP_400_BAD_REQUEST
            )

        if activation.is_expired:
            return Response(
                {'error': _('activation_code_is_expired')},
                status=wire.HTTP_400_BAD_REQUEST
            )

        user = activation.user
        user.is_active = True
        user.save(request.db)

        activation.is_used = True
        activation.save(request.db)

        return Response(
            {'message': _('account_activated_successfully')},
            status=wire.HTTP_200_OK
        )


class ResendActivationView(views.GenericAPIView):
    """Mail a fresh activation code."""

    serializer_class = ResendActivationSerializer

    def post(self, request: Any) -> Response:
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        email = serializer.validated_data['email']

        user = request.db.scalars(
            select(User).where(User.email == email,
                               User.is_active.is_(False))
        ).first()

        if user is None:
            return Response(
                {'error': _('user_not_found_with_active_code')},
                status=wire.HTTP_400_BAD_REQUEST
            )

        activation = ActivationCode.create_activation_code(request.db, user)

        try:
            send_mail(
                _('new_activation_code_title'),
                _('new_activation_code_message').format(
                    link=(f'{settings.SITE_URL}/register/activate/'
                          f'{activation.code}'),
                    expires_at=activation.expires_at.strftime("%d/%m/%Y %H:%M")
                ),
                settings.DEFAULT_FROM_EMAIL,
                [user.email],
                fail_silently=False,
            )
        except SMTPException as e:
            return Response(
                {'error': _('error_sending_email'), 'detail': str(e)},
                status=wire.HTTP_500_INTERNAL_SERVER_ERROR
            )

        return Response(
            {'message': _('new_activation_code_sent')},
            status=wire.HTTP_200_OK
        )


class PasswordResetView(views.GenericAPIView):
    """Mail a password reset link."""

    serializer_class = PasswordResetSerializer

    def post(self, request: Any) -> Response:
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        email = serializer.validated_data['email']
        user = request.db.scalars(
            select(User).where(User.email == email)).one()

        # Token and UID
        token = default_token_generator.make_token(user)
        uidb64 = urlsafe_base64_encode(str(user.pk).encode())

        # Send Email
        try:
            reset_url = f"{settings.SITE_URL}/forgot-password/{uidb64}/{token}"
            send_mail(
                _('password_reset_title'),
                _('password_reset_message').format(link=reset_url),
                settings.DEFAULT_FROM_EMAIL,
                [email],
                fail_silently=False,
            )
        except SMTPException as e:
            return Response(
                {'error': _('error_sending_email'), 'detail': str(e)},
                status=wire.HTTP_500_INTERNAL_SERVER_ERROR
            )

        return Response({
            'message': _('password_reset_success_message_link_sent')
        })


class PasswordResetConfirmView(views.GenericAPIView):
    """Check a password reset link and replace the password."""

    serializer_class = PasswordResetConfirmSerializer

    def get(self, request: Any, uidb64: str, token: str) -> Response:
        try:
            # Check Token and UID
            uid = urlsafe_base64_decode(uidb64).decode()
            user = request.db.get(User, int(uid))
        except (TypeError, ValueError):
            user = None

        if user is None:
            return Response(
                {'error': _('invalid_link')},
                status=wire.HTTP_400_BAD_REQUEST
            )

        if not default_token_generator.check_token(user, token):
            return Response(
                {'error': _('invalid_token_or_expired')},
                status=wire.HTTP_400_BAD_REQUEST
            )

        return Response({'valid': True})

    def post(self, request: Any) -> Response:
        serializer = self.get_serializer(data=request.data)
        serializer.is_valid(raise_exception=True)

        user = serializer.validated_data['user']
        password = serializer.validated_data['password']

        user.set_password(password)
        user.save(request.db)

        return Response({
            'message': _('password_reset_success_message')
        })
