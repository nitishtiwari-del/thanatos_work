"""The message catalogue of the API.

Every message the API answers with lives here, in Turkish and in the English
the old catalogues translated it to. Untranslated messages read the same in
both languages and are only listed once.
"""

CATALOGUE = {
    # Framework messages
    'A server error occurred.': {'tr': 'Sunucu hatası oluştu.'},
    'Authentication credentials were not provided.': {'tr': 'Giriş bilgileri verilmedi.'},
    'Incorrect authentication credentials.': {'tr': 'Giriş bilgileri hatalı.'},
    'You do not have permission to perform this action.':
        {'tr': 'Bu işlemi yapmak için izniniz bulunmuyor.'},
    'Not found.': {'tr': 'Bulunamadı.'},
    'Method "{method}" not allowed.': {'tr': '"{method}" metoduna izin verilmiyor.'},
    'Malformed request.': {'tr': 'Bozuk istek.'},
    'Unsupported media type "{media_type}" in request.':
        {'tr': 'İstekte desteklenmeyen medya tipi: "{media_type}".'},
    'Could not satisfy the request Accept header.':
        {'tr': 'İsteğe ait Accept başlık bilgisi yanıt verilecek başlık bilgileri arasında değil.'},
    'Invalid page.': {'tr': 'Geçersiz sayfa.'},
    'Invalid input.': {'tr': 'Geçersiz giriş.'},
    'Invalid token.': {'tr': 'Geçersiz simge.'},
    'User inactive or deleted.': {'tr': 'Kullanıcı aktif değil ya da silinmiş'},
    'User inactive or deleted': {'tr': 'Kullanıcı aktif değil ya da silinmiş'},
    'Invalid token header. No credentials provided.':
        {'tr': 'Geçersiz token başlığı. Kimlik bilgileri eksik.'},
    'Invalid token header. Token string should not contain invalid characters.':
        {'tr': 'Geçersiz token başlığı. Token geçersiz karakter içermemeli.'},
    'Invalid token header. Token string should not contain spaces.':
        {'tr': "Geçersiz token başlığı. Token'da boşluk olmamalı."},
    'Invalid token formatı.': {},
    'Kullanıcı hesabı aktif değil.': {},

    # Field level messages
    'This field is required.': {'tr': 'Bu alan zorunlu.'},
    'This field may not be blank.': {'tr': 'Bu alan boş bırakılmamalı.'},
    'This field may not be null.': {'tr': 'Bu alan boş bırakılmamalı.'},
    'Enter a valid email address.': {'tr': 'Geçerli bir e-posta adresi girin.'},
    'Enter a valid URL.': {'tr': 'Geçerli bir URL girin.'},
    'Ensure this field has at least {min_length} characters.':
        {'tr': 'Bu alanın en az {min_length} karakter barındırdığından emin olun.'},
    'Ensure this field has no more than {max_length} characters.':
        {'tr': 'Bu alanın {max_length} karakterden fazla karakter barındırmadığından emin olun.'},
    '{model_name} with this {field_label} already exists.':
        {'tr': 'Bu {field_label} alanına sahip {model_name} zaten mevcut.'},
    'Invalid pk "{pk_value}" - object does not exist.':
        {'tr': 'Geçersiz pk "{pk_value}" - obje bulunamadı.'},
    'Incorrect type. Expected pk value, received {data_type}.':
        {'tr': 'Hatalı tip. Pk değeri beklenirken, alınan {data_type}.'},
    'Expected a list of items but got type "{input_type}".':
        {'tr': 'Elemanların listesi beklenirken "{input_type}" alındı.'},
    'This list may not be empty.': {'tr': 'Bu liste boş olmamalı.'},
    'Invalid data. Expected a dictionary, but got {datatype}.':
        {'tr': 'Geçersiz veri. Sözlük bekleniyordu fakat {datatype} geldi. '},
    'Invalid value.': {'tr': 'Geçersiz değer.'},
    'Not a valid string.': {},
    'Must be a valid boolean.': {},
    'No file was submitted.': {'tr': 'Hiçbir dosya verilmedi.'},
    'The submitted data was not a file. Check the encoding type on the form.':
        {'tr': 'Gönderilen veri dosya değil. Formdaki kodlama tipini kontrol edin.'},
    'The submitted file is empty.': {'tr': 'Gönderilen dosya boş.'},
    'Upload a valid image. The file you uploaded was either not an image or a corrupted image.':
        {'tr': 'Geçerli bir resim yükleyin. Yüklediğiniz dosya resim değil ya da bozuk.'},
    'Invalid integer.': {},
    'A valid integer is required.': {'tr': 'Geçerli bir tam sayı girin.'},

    # Model labels
    'ID': {},
    'password': {'tr': 'parola'},

    # Project messages
    'not_found': {'tr': 'Kayıt bulunamadı', 'en': 'Not found'},
    'article_created_successfully': {'tr': 'Makale başarıyla oluşturuldu.',
                                     'en': 'Article created successfully.'},
    'unable_to_authenticate_with_provided_credentials': {
        'tr': 'Sağlanan kimlik bilgileriyle kimlik doğrulaması yapılamıyor',
        'en': 'Unable to authenticate with provided credentials'},
    'passwords_do_not_match': {'tr': 'Şifreler eşleşmiyor', 'en': 'Passwords do not match'},
    'recaptcha_verification_failed': {'tr': 'CAPTCHA doğrulaması başarısız oldu.',
                                      'en': 'CAPTCHA verification failed.'},
    'welcome_to_www': {'tr': 'Pythontr.com sitemize hoşgeldiniz!',
                       'en': 'Welcome to www.pythontr.com'},
    'welcome_to_www_message': {
        'tr': 'Hesabınızı aktif hale getirmek için lütfen aşağıdaki linki tıklayınız.\n{link}\n\n'
              'Bu link {expires_at} tarihine kadar geçerlidir.\n\nPythontr.com Team',
        'en': 'Please click the link below to activate your account:\n{link}\n\n'
              'This link is valid until {expires_at}.'},
    'activation_code_is_expired': {'tr': 'Aktivasyon kodunun süresi dolmuş.',
                                    'en': 'Activation code is expired'},
    'activation_code_is_invalid': {'tr': 'Geçersiz aktivasyon kodu.',
                                   'en': 'Invalid activation code'},
    'account_activated_successfully': {'tr': 'Hesabınız başarıyla aktive edildi.',
                                       'en': 'Account activated successfully'},
    'new_activation_code_title': {'tr': 'Yeni Aktivasyon Kodu',
                                   'en': 'New Activation Code'},
    'new_activation_code_message': {
        'tr': 'Yeni aktivasyon kodunuz: {link}\nBu link {expires_at} tarihine kadar geçerlidir.\n\n'
              'Pythontr.com Team',
        'en': 'Your new activation code: {link}\nThis link is valid until {expires_at}.'},
    'new_activation_code_sent': {'tr': 'Yeni aktivasyon kodu email adresinize gönderildi.',
                                 'en': 'New activation code sent to your email address.'},
    'user_not_found_with_active_code': {
        'tr': 'Bu email adresi ile kayıtlı aktif edilmemiş hesap bulunamadı.',
        'en': 'User not found with active code'},
    'please_confirm_your_password': {'tr': 'Lütfen şifrenizi doğrulayın',
                                      'en': 'Please confirm your password'},
    'please_enter_your_current_password': {'tr': 'Lütfen güncel şifrenizi doğrulayın',
                                           'en': 'Please enter your current password'},
    'current_password_is_incorrect': {'tr': 'Güncel şifreniz yanlış',
                                      'en': 'Current password is incorrect'},
    'password_reset_title': {'tr': 'Şifre Sıfırlama', 'en': 'Password Reset'},
    'password_reset_message': {
        'tr': 'Şifrenizi sıfırlamak için aşağıdaki linke tıklayın:\n{link}\n\nPythontr.com Team',
        'en': 'Please click the link below to reset your password:\n{link}\n\nPythontr.com Team'},
    'password_reset_success_message_link_sent': {
        'tr': 'Şifre sıfırlama linki email adresinize gönderildi.',
        'en': 'Password reset link sent to your email address.'},
    'password_reset_success_message': {'tr': 'Şifreniz başarıyla değiştirildi.',
                                       'en': 'Password reset successfully.'},
    'invalid_link': {'tr': 'Geçersiz link', 'en': 'Invalid link'},
    'invalid_link_or_expired': {'tr': 'Geçersiz link veya süresi dolmuş',
                                'en': 'Invalid link or expired'},
    'email_not_found': {'tr': 'Bu email adresi ile kayıtlı kullanıcı bulunamadı.',
                        'en': 'Email not found'},
    'you_cannot_delete_your_own_account': {'tr': 'Kendi hesabınızı silemezsiniz.',
                                            'en': 'You cannot delete your own account'},
    'you_cannot_modify_your_own_account': {'tr': 'Kendi hesabınızı değiştiremezsiniz.',
                                           'en': 'You cannot modify your own account'},
    'invalid_token_or_expired': {'tr': 'Token geçersiz veya süresi dolmuş.',
                                 'en': 'Invalid token or expired'},
    'only_staff_can_modify_staff_status': {
        'tr': 'Sadece yöneticiler personel durumunu değiştirebilir.',
        'en': 'Only staff can modify staff status'},
    'error_sending_email': {'tr': 'Email gönderimi sırasında bir hata oluştu.',
                            'en': 'Error sending email'},
    'turkish': {'tr': 'Türkçe', 'en': 'Turkish'},
    'english': {'tr': 'İngilizce', 'en': 'English'},
}

#: Messages the project spells itself and that no catalogue translates.
ONLY_OWNER = 'You must be the owner of this object.'
ONLY_ADMINS_MAY_CHANGE_APPROVAL = 'Onay durumunu sadece yöneticiler değiştirebilir.'
INVALID_TOKEN_FORMAT = 'Geçersiz token formatı.'
USER_ACCOUNT_INACTIVE = 'Kullanıcı hesabı aktif değil.'

DEFAULT_LANGUAGE = 'tr'


def translate(message, language=DEFAULT_LANGUAGE):
    """Return ``message`` in ``language``, the message itself when unknown."""
    if not isinstance(message, str):
        return message
    entry = CATALOGUE.get(message)
    if entry is None:
        return message
    return entry.get(language) or message


def gettext(message, language=DEFAULT_LANGUAGE):
    """Translate ``message``, the convenient spelling of :func:`translate`."""
    return translate(message, language)
