import sys

import requests

from app import serializers, settings
from app.translation import gettext_lazy as _

from core.models import Comment


class CommentSerializer(serializers.ModelSerializer):
    comments = serializers.SerializerMethodField()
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

    def get_comments(self, obj):
        serializer = CommentSerializer(
            obj.comments,
            many=True,
            context=self.context
        )
        return serializer.data

    class Meta:
        model = Comment
        fields = [
            'id',
            'content',
            'email',
            'name',
            'ip',
            'user',
            'content_type',
            'object_id',
            'comments',
        ]
        if not settings.DEBUG and 'test' not in sys.argv:
            fields.append('captcha')
