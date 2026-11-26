"""The serializers of the users of the site."""
import os

from app.api.exceptions import ValidationError
from app.api.fields import BooleanField, CharField, EmailField, ReadOnlyField
from app.api.serializers import ModelSerializer, Serializer
from app.i18n import gettext
from core.auth import authenticate
from core.models import User
from core.tokens import default_token_generator, force_str, urlsafe_base64_decode

#: The captcha field is only asked for in production.
TESTING = os.environ.get('FLASK_TESTING', '').lower() == 'true'


class UserSerializer(ModelSerializer):
    """The user a request signs up, or the profile of its own user."""

    image_url = ReadOnlyField()
    is_staff = BooleanField(required=False)
    confirm_password = CharField(write_only=True, required=False)
    current_password = CharField(write_only=True, required=False)

    class Meta:
        model = User
        fields = [
            'email', 'password', 'confirm_password', 'username',
            'name', 'surname', 'image', 'about_me', 'linkedin',
            'github', 'is_notification_email', 'image_url', 'slug',
            'is_staff', 'current_password',
        ]
        read_only_fields = ('id', 'slug')
        extra_kwargs = {
            'password': {
                'write_only': True, 'min_length': 5,
            },
        }

    def validate(self, data):
        """Refuse a password that is not confirmed, or not the current one."""
        password = data.get('password')
        if password:
            confirm_password = data.get('confirm_password')
            current_password = data.get('current_password')

            if not confirm_password:
                raise ValidationError(
                    {'confirm_password': gettext('please_confirm_your_password')})

            if password != confirm_password:
                raise ValidationError(
                    {'confirm_password': gettext('passwords_do_not_match')})

            request = self.context.get('request')
            if request is not None and request.method in ('PUT', 'PATCH'):
                if not current_password:
                    raise ValidationError(
                        {'current_password':
                         gettext('please_enter_your_current_password')})

                user = request.user
                if not user.check_password(current_password):
                    raise ValidationError(
                        {'current_password':
                         gettext('current_password_is_incorrect')})

        return data

    def validate_is_staff(self, value):
        """Refuse a staff status a non staff user changes."""
        request = self.context.get('request')
        if self.instance is not None and request is not None \
                and request.method in ('PUT', 'PATCH'):
            if value != self.instance.is_staff and not request.user.is_staff:
                raise ValidationError(
                    gettext('only_staff_can_modify_staff_status'))
        return value

    def create(self, validated_data):
        """Create the user the request signs up."""
        validated_data['is_staff'] = False
        password = validated_data.pop('password')
        validated_data.pop('confirm_password', None)
        validated_data.pop('current_password', None)

        return User.objects.create_user(password=password, **validated_data)

    def update(self, instance, validated_data):
        """Update the profile of the user."""
        password = validated_data.pop('password', None)
        validated_data.pop('confirm_password', None)
        validated_data.pop('current_password', None)

        if password:
            instance.set_password(password)

        for name, value in validated_data.items():
            setattr(instance, name, value)
        instance.save()
        return instance


class AuthTokenSerializer(Serializer):
    """Serializer for the user authentication object"""

    email = CharField()
    password = CharField(trim_whitespace=False)

    def validate(self, attrs):
        """Validate and authenticate the user."""
        email = attrs.get('email')
        password = attrs.get('password')

        user = authenticate(
            request=self.context.get('request'),
            username=email,
            password=password,
        )
        if not user:
            raise ValidationError(
                gettext('unable_to_authenticate_with_provided_credentials'))

        attrs['user'] = user
        return attrs


class PasswordResetSerializer(Serializer):
    """Serializer of the email address a password is reset for."""

    email = EmailField()


class PasswordResetConfirmSerializer(Serializer):
    """Serializer of the password a reset link asks for."""

    uidb64 = CharField()
    token = CharField()
    password = CharField(min_length=5)

    def validate(self, attrs):
        """Return the user the reset link belongs to."""
        from core.models import get_user_model

        try:
            uid = force_str(urlsafe_base64_decode(attrs.get('uidb64')))
            user = get_user_model().objects.get(pk=uid)
        except (TypeError, ValueError, get_user_model().DoesNotExist):
            raise ValidationError({'error': gettext('invalid_link_or_expired')})

        if not default_token_generator.check_token(user, attrs.get('token')):
            raise ValidationError({'error': gettext('invalid_link_or_expired')})

        attrs['user'] = user
        return attrs


class ResendActivationSerializer(Serializer):
    """Serializer of the email address an activation code is resent to."""

    email = EmailField()
