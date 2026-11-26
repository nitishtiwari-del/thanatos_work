"""The translation layer the retired stack provided.

The retired framework shipped a compiled Turkish catalogue, so its own
vocabulary reached the client in Turkish. This project's own message keys
were never compiled -- ``locale/tr`` and ``locale/en`` ship as ``.po``
sources only -- so they travel to the client as the key itself, which is what
``gettext`` does with an untranslated message.
"""

from __future__ import annotations

from typing import Any

# The compiled catalogue of the retired framework, Turkish renderings of its
# own vocabulary. Messages the catalogue never carried are returned as they
# arrived, exactly like an untranslated gettext message.
CATALOGUE = {
    'tr': {
        'Authentication credentials were not provided.':
            'Giriş bilgileri verilmedi.',
        'Incorrect authentication credentials.':
            'Giriş bilgileri hatalı.',
        'Invalid token.': 'Geçersiz token.',
        'Invalid token format.': 'Geçersiz token formatı.',
        'Invalid token header. No credentials provided.':
            'Geçersiz token başlığı. Kimlik bilgileri eksik.',
        'Invalid token header. Token string should not contain spaces.':
            "Geçersiz token başlığı. Token'da boşluk olmamalı.",
        'User inactive or deleted.':
            'Kullanıcı aktif değil ya da silinmiş.',
        'You do not have permission to perform this action.':
            'Bu işlemi yapmak için izniniz bulunmuyor.',
        'Method "{method}" not allowed.':
            '"{method}" metoduna izin verilmiyor.',
        'Unsupported media type "{media_type}" in request.':
            'İstekte desteklenmeyen medya tipi: "{media_type}".',
        'Not found.': 'Bulunamadı.',
        'Invalid page.': 'Geçersiz sayfa.',
        'This field is required.': 'Bu alan zorunlu.',
        'This field may not be null.': 'Bu alan boş bırakılmamalı.',
        'This field may not be blank.': 'Bu alan boş bırakılmamalı.',
        'A valid integer is required.': 'Geçerli bir tam sayı giriniz.',
        'Enter a valid email address.': 'Geçerli bir e-posta adresi girin.',
        'Incorrect type. Expected pk value, received {data_type}.':
            'Hatalı tip. Pk değeri beklenirken, alınan {data_type}.',
        'Invalid pk "{pk_value}" - object does not exist.':
            'Geçersiz pk "{pk_value}" - obje bulunamadı.',
        'Ensure this field has at least {min_length} characters.':
            'Bu alanın en az {min_length} karakter barındırdığından '
            'emin olun.',
        'Ensure this field has no more than {max_length} characters.':
            'Bu alanın {max_length} karakterden fazla karakter '
            'barındırmadığından '
            'emin olun.',
        'Could not satisfy the request Accept header.':
            'İsteğe ait Accept başlık bilgisi yanıt verilecek başlık '
            'bilgileri arasında değil.',
        'Invalid data. Expected a dictionary, but got {datatype}.':
            'Geçersiz veri. Bir sözlük bekleniyor, ama var {datatype}.',
        'Malformed request.': 'Bozuk istek.',
        'Invalid format. Expected type is JSON.':
            'Geçersiz format. JSON bekleniyor.',
        '%(model_name)s with this %(field_label)s already exists.':
            'Bu %(field_label)s alanına sahip %(model_name)s zaten mevcut.',
        'Expected a list of items but got type "{input_type}".':
            'Elemanların listesi beklenirken "{input_type}" alındı.',
        'This list may not be empty.': 'Bu liste boş olmamalı.',
        'No file was submitted.': 'Hiçbir dosya verilmedi.',
        'The submitted file is empty.': 'Gönderilen dosya boş.',
        'No filename could be determined.': 'Hiçbir dosya adı belirlenemedi.',
        'Ensure this filename has at most {max_length} characters '
        '(it has {length}).':
            'Bu dosya adının en fazla {max_length} karakter uzunluğunda '
            'olduğundan emin olun. (şu anda {length} karakter).',
        'The submitted data was not a file. Check the encoding type on the '
        'form.':
            'Gönderilen veri dosya değil. Formdaki kodlama tipini '
            'kontrol edin.',
        'Upload a valid image. The file you uploaded was either not an image '
        'or a corrupted image.':
            'Geçerli bir resim yükleyin. Yüklediğiniz dosya resim değil ya da '
            'bozuk.',
        'Unable to log in with provided credentials.':
            'Verilen bilgiler ile giriş sağlanamadı.',
        'This field cannot be null.': 'Bu alan boş olamaz.',
    },
}


def gettext(message: str, language: str = None) -> str:
    """Translate a message, passing an untranslated message through as is."""
    if language is None:
        from app import settings
        language = settings.LANGUAGE_CODE
    return CATALOGUE.get(language, {}).get(message, message)


def format_message(message: str, **params: Any) -> str:
    """Render a message that may carry ``{name}`` placeholders."""
    return message.format(**params)
