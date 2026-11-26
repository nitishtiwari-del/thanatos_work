import sys

import requests
from sqlalchemy import select

from app import serializers, settings
from app.authentication import authenticate
from app.security import default_token_generator, urlsafe_base64_decode
from app.translation import gettext_lazy as _

from core.models import User


class UserSerializer(serializers.ModelSerializer):
    image_url = serializers.ReadOnlyField()
    is_staff = serializers.BooleanField(required=False)
    confirm_password = serializers.CharField(
        write_only=True,
        required=False,
        style={'input_type': 'password'}
    )
    current_password = serializers.CharField(
        write_only=True,
        required=False,
        style={'input_type': 'password'}
    )
    if not settings.DEBUG and 'test' not in sys.argv:
        captcha = serializers.CharField(write_only=True, required=True)

        def validate_captcha(self, value):
            recaptcha_url = settings.RECAPTCHA_URL
            payload = {
                "secret": settings.RECAPTCHA_SECRET_KEY,
                "response": value
            }
            response = requests.post(recaptcha_url, data=payload)
            result = response.json()

            if not result.get("success"):
                raise serializers.ValidationError(
                    _("recaptcha_verification_failed"))

            return value

    class Meta:
        model = User
        fields = [
            'email', 'password', 'confirm_password', 'username',
            'name', 'surname', 'image', 'about_me', 'linkedin',
            'github', 'is_notification_email', 'image_url', 'slug',
            'is_staff', 'current_password',
        ]
        if not settings.DEBUG and 'test' not in sys.argv:
            fields.append('captcha')

        read_only_fields = ('id', 'slug')
        extra_kwargs = {
            'password': {
                'write_only': True, 'min_length': 5,
                'style': {'input_type': 'password'}
            },
            # An account that is opened without one is named after the
            # half of its address in front of the @.
            'username': {'required': False},
        }

    def validate(self, data):
        password = data.get('password')
        if password:
            confirm_password = data.get('confirm_password')
            current_password = data.get('current_password')

            if not confirm_password:
                raise serializers.ValidationError({
                    'confirm_password': _('please_confirm_your_password')
                })

            if password != confirm_password:
                raise serializers.ValidationError({
                    "confirm_password": _("passwords_do_not_match")
                    })

            if self.context['request'].method in ['PUT', 'PATCH']:
                if not current_password:
                    raise serializers.ValidationError({
                        'current_password': _(
                            'please_enter_your_current_password'
                        )
                    })

                user = self.context['request'].user
                if not user.check_password(current_password):
                    raise serializers.ValidationError({
                        'current_password': _('current_password_is_incorrect')
                    })

        return data

    def validate_is_staff(self, value):
        request = self.context.get('request')
        if self.instance and request.method in ['PUT', 'PATCH']:
            if value != self.instance.is_staff and not request.user.is_staff:
                raise serializers.ValidationError(
                    _('only_staff_can_modify_staff_status'))
        return value

    def create(self, validated_data):
        validated_data['is_staff'] = False
        password = validated_data.pop('password')
        validated_data.pop('confirm_password')
        if not settings.DEBUG and 'test' not in sys.argv:
            validated_data.pop('captcha')
        return User.create_user(
            self.context['session'],
            password=password,
            **validated_data
        )

    def update(self, instance, validated_data):
        password = validated_data.pop('password', None)
        if self.partial:
            validated_data.pop('confirm_password', None)
            validated_data.pop('current_password', None)
        else:
            validated_data.pop('confirm_password')
            validated_data.pop('current_password')
        if password:
            instance.set_password(password)
        return super().update(instance, validated_data)


class AuthTokenSerializer(serializers.Serializer):
    """Serializer for the user authentication object"""
    email = serializers.CharField()
    password = serializers.CharField(
        style={'input_type': 'password'},
        trim_whitespace=False
    )

    if not settings.DEBUG and 'test' not in sys.argv:
        captcha = serializers.CharField(write_only=True, required=True)

        def validate_captcha(self, value):
            recaptcha_url = settings.RECAPTCHA_URL
            payload = {
                "secret": settings.RECAPTCHA_SECRET_KEY,
                "response": value
            }
            response = requests.post(recaptcha_url, data=payload)
            result = response.json()

            if not result.get("success"):
                raise serializers.ValidationError(
                    _("recaptcha_verification_failed"))

            return value

    def validate(self, attrs):
        """Validate and authenticate the user"""
        email = attrs.get('email')
        password = attrs.get('password')

        user = authenticate(
            self.context['session'],
            email=email,
            password=password
        )
        if not user:
            msg = _('unable_to_authenticate_with_provided_credentials')
            raise serializers.ValidationError(msg)

        attrs['user'] = user
        return attrs


class PasswordResetSerializer(serializers.Serializer):
    email = serializers.EmailField()

    if not settings.DEBUG and 'test' not in sys.argv:
        captcha = serializers.CharField(write_only=True, required=True)

        def validate_captcha(self, value):
            recaptcha_url = settings.RECAPTCHA_URL
            payload = {
                "secret": settings.RECAPTCHA_SECRET_KEY,
                "response": value
            }
            response = requests.post(recaptcha_url, data=payload)
            result = response.json()
            if not result.get("success"):
                raise serializers.ValidationError(
                    _("recaptcha_verification_failed"))
            return value

    def validate_email(self, value):
        user = self.context['session'].scalars(
            select(User).where(User.email == value)).first()
        if user is None:
            raise serializers.ValidationError({"error": _('email_not_found')})
        return value


class PasswordResetConfirmSerializer(serializers.Serializer):
    password = serializers.CharField(
        write_only=True,
        min_length=8,
        style={'input_type': 'password'}
    )
    confirm_password = serializers.CharField(
        write_only=True,
        style={'input_type': 'password'}
    )
    token = serializers.CharField()
    uidb64 = serializers.CharField()

    if not settings.DEBUG and 'test' not in sys.argv:
        captcha = serializers.CharField(write_only=True, required=True)

        def validate_captcha(self, value):
            recaptcha_url = settings.RECAPTCHA_URL
            payload = {
                "secret": settings.RECAPTCHA_SECRET_KEY,
                "response": value
            }
            response = requests.post(recaptcha_url, data=payload)
            result = response.json()
            if not result.get("success"):
                raise serializers.ValidationError(
                    _("recaptcha_verification_failed"))
            return value

    def validate(self, data):
        if data['password'] != data['confirm_password']:
            raise serializers.ValidationError(
                {'confirm_password': _('passwords_do_not_match')}
            )
        try:
            uid = urlsafe_base64_decode(data['uidb64']).decode()
            user = self.context['session'].get(User, int(uid))
        except (TypeError, ValueError):
            raise serializers.ValidationError({'error': _('invalid_link')})

        if user is None:
            raise serializers.ValidationError({'error': _('invalid_link')})

        if not default_token_generator.check_token(user, data['token']):
            raise serializers.ValidationError(
                {'error': _('invalid_link_or_expired')})

        data['user'] = user
        return data


class ResendActivationSerializer(serializers.Serializer):
    email = serializers.EmailField()

    if not settings.DEBUG and 'test' not in sys.argv:
        captcha = serializers.CharField(write_only=True, required=True)

        def validate_captcha(self, value):
            recaptcha_url = settings.RECAPTCHA_URL
            payload = {
                "secret": settings.RECAPTCHA_SECRET_KEY,
                "response": value
            }
            response = requests.post(recaptcha_url, data=payload)
            result = response.json()

            if not result.get("success"):
                raise serializers.ValidationError(
                    _("recaptcha_verification_failed"))

            return value
