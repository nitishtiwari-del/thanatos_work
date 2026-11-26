"""The serializer the articles answer with."""
import base64

from app.api.exceptions import ValidationError
from app.api.fields import CharField, ReadOnlyField
from app.api.messages import ONLY_ADMINS_MAY_CHANGE_APPROVAL
from app.api.serializers import ModelSerializer
from app.api.storage import store
from core.models import Article
from core.models.model_article import article_image_file_path
from core.storage import ContentFile
from core.text import slugify

from .serializer_comment import CommentSerializer


class ArticleSerializer(ModelSerializer):
    """An article of the site."""

    image_url = ReadOnlyField()
    username = CharField(source='user.username', read_only=True)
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
        """Only a staff user may approve an article."""
        request = self.context.get('request')

        if 'is_approval' in data:
            if not request.user.is_staff and data['is_approval'] is True:
                raise ValidationError(
                    {"is_approval": ONLY_ADMINS_MAY_CHANGE_APPROVAL})
            if data['is_approval'] is True:
                data['approval_user'] = request.user
            elif data['is_approval'] is False:
                data['approval_user'] = None
        return data

    def to_internal_value(self, data):
        """Store the image of the request, decoding it when it is base 64."""
        if isinstance(data, dict) and data.get('image'):
            value = data['image']
            if isinstance(value, str) and value.startswith('data:image'):
                header, image = value.strip().split(';base64,')
                extension = header.split('/')[-1]
                filename = slugify(data.get('title', 'temp'))[:50]
                data = dict(data)
                data['image'] = ContentFile(
                    base64.b64decode(image),
                    name='{}.{}'.format(filename, extension))

        validated = super().to_internal_value(data)
        if validated.get('image') is not None \
                and not isinstance(validated['image'], str):
            validated['image'] = store(self.instance, validated['image'],
                                       article_image_file_path)
        return validated
