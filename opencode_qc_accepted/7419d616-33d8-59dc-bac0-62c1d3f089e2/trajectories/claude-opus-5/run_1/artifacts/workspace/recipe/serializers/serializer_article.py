import base64

from app import serializers
from app.files import UploadedFile
from app.utils import slugify

from core.models import Article

from .serializer_comment import CommentSerializer


class ArticleSerializer(serializers.ModelSerializer):
    image_url = serializers.ReadOnlyField()
    username = serializers.CharField(source='user.username', read_only=True)
    comments = CommentSerializer(many=True, required=False, read_only=True)

    class Meta:
        model = Article
        fields = ('id', 'categories', 'title', 'title_h1', 'description',
                  'content', 'image', 'read_count', 'image_url', 'slug',
                  'user', 'username', 'is_active', 'is_approval',
                  'approval_user', 'is_delete', 'comments', 'created_at',
                  'updated_at')
        read_only_fields = ('id', 'slug', 'read_count', 'comments',
                            'created_at', 'updated_at')

    def validate(self, data):
        request = self.context.get('request')

        if 'is_approval' in data:
            if not request.user.is_staff and data['is_approval'] is True:
                raise serializers.ValidationError({
                    "is_approval": (
                        "Onay durumunu sadece yöneticiler değiştirebilir."
                    )
                })
            if data['is_approval'] is True:
                data['approval_user'] = request.user
            elif data['is_approval'] is False:
                data['approval_user'] = None
        return data

    def to_internal_value(self, data):
        if 'image' in data and data['image']:
            if isinstance(data['image'], str) and data[
                               'image'].startswith('data:image'):
                image_format, imgstr = data['image'].strip().split(';base64,')
                ext = image_format.split('/')[-1]

                if 'title' in data:
                    filename = slugify(data['title'])[:50]
                else:
                    filename = 'temp'

                data = data.copy()
                data['image'] = UploadedFile(
                    name=f'{filename}.{ext}',
                    content=base64.b64decode(imgstr),
                )

        return super().to_internal_value(data)
