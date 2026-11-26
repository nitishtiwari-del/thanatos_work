"""The account documents the user routes read and write."""

from __future__ import annotations

from app import exceptions, fields, query, security, translation
from app.serializers import ModelSerializer, Serializer
from core.models import User


class UserSerializer(ModelSerializer):
    """An account, its picture addressed through ``image_url``."""

    model = User
    declared_fields_order = (
        'email', 'password', 'confirm_password', 'username', 'name',
        'surname', 'image', 'about_me', 'linkedin', 'github',
        'is_notification_email', 'image_url', 'slug', 'is_staff',
        'current_password',
    )
    model_fields = {
        'email': (fields.EmailField, {'max_length': 255}),
        'password': (fields.CharField, {'write_only': True, 'min_length': 5,
                                        'max_length': 128}),
        'username': (fields.CharField, {'max_length': 255}),
        'name': (fields.CharField, {'required': False, 'allow_blank': True,
                                    'max_length': 255}),
        'surname': (fields.CharField, {'required': False, 'allow_blank': True,
                                       'max_length': 255}),
        'image': (fields.ImageField,
                  {'max_length': 100, 'required': False, 'allow_null': True}),
        'about_me': (fields.CharField, {'required': False,
                                        'allow_blank': True,
                                        'max_length': None}),
        'linkedin': (
            fields.CharField,
            {'required': False, 'allow_blank': True, 'max_length': 255},
        ),
        'github': (
            fields.CharField,
            {'required': False, 'allow_blank': True, 'max_length': 255},
        ),
        'is_notification_email': (fields.BooleanField, {'required': False}),
        'slug': (fields.SlugField, {'max_length': 150}),
    }
    unique_fields = ('email', 'username', 'slug')
    read_only_fields = ('id', 'slug')

    image_url = fields.ReadOnlyField()
    is_staff = fields.BooleanField(required=False)
    confirm_password = fields.CharField(write_only=True, required=False)
    current_password = fields.CharField(write_only=True, required=False)

    def validate(self, data):
        """A password needs its confirmation, and its current one on change."""
        password = data.get('password')
        if password:
            confirm_password = data.get('confirm_password')
            current_password = data.get('current_password')

            if not confirm_password:
                raise exceptions.ValidationError({
                    'confirm_password':
                        translation.gettext('please_confirm_your_password')
                })

            if password != confirm_password:
                raise exceptions.ValidationError({
                    'confirm_password':
                        translation.gettext('passwords_do_not_match')
                })

            if self.context['request'].method in ('PUT', 'PATCH'):
                if not current_password:
                    raise exceptions.ValidationError({
                        'current_password': translation.gettext(
                            'please_enter_your_current_password'
                        )
                    })

                user = self.context['request'].user
                if not user.check_password(current_password):
                    raise exceptions.ValidationError({
                        'current_password':
                            translation.gettext(
                                'current_password_is_incorrect')
                    })

        return data

    def validate_is_staff(self, value):
        """Only the staff may raise another account's staff flag."""
        request = self.context.get('request')
        if self.instance and request.method in ('PUT', 'PATCH'):
            if value != self.instance.is_staff and not request.user.is_staff:
                raise exceptions.ValidationError(
                    translation.gettext('only_staff_can_modify_staff_status')
                )
        return value

    def create(self, validated_data):
        """Register the account, unprivileged, with its own password."""
        validated_data['is_staff'] = False
        password = validated_data.pop('password')
        validated_data.pop('confirm_password')
        return User.objects.create_user(self.context['session'],
                                        password=password, **validated_data)

    def update(self, instance, validated_data):
        """Change the password when one arrives, then the named fields."""
        password = validated_data.pop('password', None)
        if self.partial:
            validated_data.pop('confirm_password', None)
            validated_data.pop('current_password', None)
        else:
            validated_data.pop('confirm_password')
            validated_data.pop('current_password')
        if password:
            instance.set_password(password)
        for name, value in validated_data.items():
            setattr(instance, name, value)
        return instance.save(self.context['session'])


class AuthTokenSerializer(Serializer):
    """The credentials a token is obtained with."""

    email = fields.CharField()
    password = fields.CharField()

    def validate(self, attrs):
        """The account the credentials name, when it can be signed in."""
        email = attrs.get('email')
        password = attrs.get('password')

        user = security.authenticate(self.context['session'],
                                     email=email, password=password)
        if not user:
            raise exceptions.ValidationError(
                translation.gettext(
                    'unable_to_authenticate_with_provided_credentials'
                ), code='authentication'
            )

        attrs['user'] = user
        return attrs


class PasswordResetSerializer(Serializer):
    """The address a reset link is mailed to."""

    email = fields.EmailField()

    def validate_email(self, value):
        """Refuse an address no account carries, by a field check."""
        session = self.context['session']
        if not query.lookup(session, User, email=value).first():
            raise exceptions.ValidationError(
                {'error': translation.gettext('email_not_found')}
            )
        return value


class PasswordResetConfirmSerializer(Serializer):
    """The new password and the link it is confirmed through."""

    password = fields.CharField(write_only=True, min_length=8)
    confirm_password = fields.CharField(write_only=True)
    token = fields.CharField()
    uidb64 = fields.CharField()

    def validate(self, data):
        """The account the link names, when the token still verifies."""
        if data['password'] != data['confirm_password']:
            raise exceptions.ValidationError(
                {'confirm_password':
                    translation.gettext('passwords_do_not_match')}
            )
        try:
            uid = security.force_str(
                security.urlsafe_base64_decode(data['uidb64']))
            user = query.get_row(self.context['session'], User, pk=uid)
        except (TypeError, ValueError, exceptions.ObjectDoesNotExist):
            raise exceptions.ValidationError(
                {'error': translation.gettext('invalid_link')}
            )

        if not security.default_token_generator.check_token(
                user, data['token']):
            raise exceptions.ValidationError(
                {'error': translation.gettext('invalid_link_or_expired')}
            )

        data['user'] = user
        return data


class ResendActivationSerializer(Serializer):
    """The address a fresh activation code is mailed to."""

    email = fields.EmailField()
