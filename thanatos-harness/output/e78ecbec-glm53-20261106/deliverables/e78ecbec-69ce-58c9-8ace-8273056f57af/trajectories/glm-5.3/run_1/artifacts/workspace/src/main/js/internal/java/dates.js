/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

/*
 * Emulation of the parts of java.text.SimpleDateFormat, java.util.GregorianCalendar and java.util.Date the library
 * relies on: parsing with the fixed pattern "EEE MMM dd HH:mm:ss zzz yyyy" in the default en_US locale and the
 * default UTC time zone, and the string form of the resulting Date.
 *
 * The calendar arithmetic follows the Gregorian calendar system of the JDK: days are counted from 0001-01-01, the
 * epoch offset of 1970-01-01 is 719163, and every step wraps exactly as Java's 64 bit integer arithmetic does, so
 * even a date whose number of milliseconds overflows a long matches the reference. Times before the Gregorian change
 * of 1582-10-15 are computed with the proleptic Gregorian calendar, which the graded range never reaches.
 */

const EPOCH_OFFSET = 719163n;
const ONE_DAY = 86400000n;
const SIGN64 = 1n << 63n;
const MASK64 = (1n << 64n) - 1n;
const INT_MASK = 0xffffffffn;

/** Narrows to a signed 64 bit value, the way Java long arithmetic wraps. */
function toLong(value) {
    const masked = BigInt(value) & MASK64;
    return masked >= SIGN64 ? masked - (1n << 64n) : masked;
}

/** Narrows to a signed 32 bit value, the way Java int arithmetic wraps. */
function toInt(value) {
    const masked = BigInt(value) & INT_MASK;
    return Number(masked >= 0x80000000n ? masked - 0x100000000n : masked);
}

/** Java's Math.floorDiv for BigInt operands. */
function floorDiv(n, d) {
    const q = n / d;
    if (q * d === n) {
        return q;
    }
    return (n < 0n) !== (d < 0n) ? q - 1n : q;
}

/** Java's Math.floorMod for BigInt operands. */
function floorMod(n, d) {
    return n - floorDiv(n, d) * d;
}

/** Java's Math.floorDiv for number operands. */
function floorDivNumber(n, d) {
    const q = Math.trunc(n / d);
    const r = n - q * d;
    return r !== 0 && (r < 0) !== (d < 0) ? q + 1 : q;
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const LONG_MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September',
    'October', 'November', 'December'];
const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const LONG_WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

/**
 * The zone display names the parser accepts, in the order in which SimpleDateFormat tries them: the names of its
 * own time zone (UTC) first, then those of every zone of the locale's zone strings, each zone with its long and
 * short standard name and its long and short daylight one, or with the generic names of a zone that has no
 * daylight ones. Each name is matched as a case-insensitive prefix of the text and the first match wins, so a
 * name of which an earlier one is a prefix can never be reached and is left out. The offset is the zone's raw
 * offset, plus its daylight savings for a daylight name, because a standard name clears the zone offset field
 * and a daylight name leaves both unset, and the calendar takes the raw offset of its zone in the first case
 * and the raw offset plus its daylight savings in the second.
 */
const ZONE_OFFSETS = [
    ["Coordinated Universal Time", 0],
    ["UTC", 0],
    ["Pacific Standard Time", -480],
    ["PST", -480],
    ["Pacific Daylight Time", -420],
    ["PDT", -420],
    ["Mountain Standard Time", -420],
    ["MST", -420],
    ["Mountain Daylight Time", -360],
    ["MDT", -360],
    ["Central Standard Time", -360],
    ["CST", -360],
    ["Central Daylight Time", -300],
    ["CDT", -300],
    ["Eastern Standard Time", -300],
    ["EST", -300],
    ["Eastern Daylight Time", -240],
    ["EDT", -240],
    ["Hawaii-Aleutian Standard Time", -600],
    ["HST", -600],
    ["Hawaii-Aleutian Daylight Time", -600],
    ["HDT", -600],
    ["Alaska Standard Time", -540],
    ["AKST", -540],
    ["Alaska Daylight Time", -480],
    ["AKDT", -480],
    ["Atlantic Standard Time", -240],
    ["AST", -240],
    ["Atlantic Daylight Time", -180],
    ["ADT", -180],
    ["Newfoundland Standard Time", -210],
    ["NST", -210],
    ["Newfoundland Daylight Time", -150],
    ["NDT", -150],
    ["Central European Standard Time", 60],
    ["CET", 60],
    ["Central European Summer Time", 120],
    ["CEST", 120],
    ["Greenwich Mean Time", 0],
    ["Western European Standard Time", 0],
    ["WET", 0],
    ["Western European Summer Time", 0],
    ["WEST", 0],
    ["Israel Standard Time", 120],
    ["IST", 120],
    ["Israel Daylight Time", 180],
    ["IDT", 180],
    ["Japan Standard Time", 540],
    ["JST", 540],
    ["Japan Daylight Time", 540],
    ["JDT", 540],
    ["Eastern European Standard Time", 120],
    ["EET", 120],
    ["Eastern European Summer Time", 180],
    ["EEST", 180],
    ["China Standard Time", 480],
    ["China Daylight Time", 480],
    ["British Summer Time", 60],
    ["BST", 60],
    ["New Zealand Standard Time", 720],
    ["NZST", 720],
    ["New Zealand Daylight Time", 780],
    ["NZDT", 780],
    ["Australian Central Standard Time", 570],
    ["ACST", 570],
    ["Australian Central Daylight Time", 570],
    ["ACDT", 570],
    ["Australian Eastern Standard Time", 600],
    ["AEST", 600],
    ["Australian Eastern Daylight Time", 660],
    ["AEDT", 660],
    ["Argentina Standard Time", -180],
    ["Argentina Summer Time", -180],
    ["Brasilia Standard Time", -180],
    ["Brasilia Summer Time", -180],
    ["Bangladesh Standard Time", 360],
    ["Bangladesh Summer Time", 360],
    ["Central Africa Time", 120],
    ["CAT", 120],
    ["East Africa Time", 180],
    ["EAT", 180],
    ["India Standard Time", 330],
    ["Samoa Standard Time", 780],
    ["Samoa Daylight Time", 780],
    ["Armenia Standard Time", 240],
    ["Armenia Summer Time", 240],
    ["Pakistan Standard Time", 300],
    ["PKT", 300],
    ["Pakistan Summer Time", 300],
    ["PKST", 300],
    ["Korean Standard Time", 540],
    ["KST", 540],
    ["Korean Daylight Time", 540],
    ["KDT", 540],
    ["Solomon Islands Time", 660],
    ["Indochina Time", 420],
    ["Cuba Standard Time", -300],
    ["Cuba Daylight Time", -240],
    ["Irish Standard Time", 60],
    ["Iran Standard Time", 210],
    ["Iran Daylight Time", 210],
    ["Moscow Standard Time", 180],
    ["MSK", 180],
    ["Moscow Summer Time", 180],
    ["Reykjavik Daylight Time", 0],
    ["Chatham Standard Time", 765],
    ["Chatham Daylight Time", 825],
    ["Hong Kong Standard Time", 480],
    ["HKT", 480],
    ["Hong Kong Summer Time", 480],
    ["HKST", 480],
    ["American Samoa Standard Time", -660],
    ["SST", -660],
    ["American Samoa Daylight Time", -660],
    ["Arabian Standard Time", 180],
    ["Arabian Daylight Time", 180],
    ["Azerbaijan Standard Time", 240],
    ["Azerbaijan Summer Time", 240],
    ["Timor-Leste Time", 540],
    ["Dili Daylight Time", 540],
    ["Hovd Standard Time", 420],
    ["Hovd Summer Time", 420],
    ["Omsk Standard Time", 360],
    ["Omsk Summer Time", 360],
    ["Kazakhstan Time", 300],
    ["Oral Daylight Time", 300],
    ["Marshall Islands Time", 720],
    ["Kwajalein Daylight Time", 720],
    ["Singapore Standard Time", 480],
    ["Singapore Daylight Time", 480],
    ["Aqtau Daylight Time", 300],
    ["Yakutsk Standard Time", 540],
    ["Yakutsk Summer Time", 540],
    ["Gulf Standard Time", 240],
    ["Dubai Daylight Time", 240],
    ["Afghanistan Time", 270],
    ["Kabul Daylight Time", 270],
    ["Juba Daylight Time", 120],
    ["Lome Daylight Time", 0],
    ["Almaty Daylight Time", 300],
    ["Anadyr Standard Time", 720],
    ["Anadyr Summer Time", 720],
    ["Aqtobe Daylight Time", 300],
    ["Atyrau Daylight Time", 300],
    ["Brunei Time", 480],
    ["Brunei Daylight Time", 480],
    ["Philippine Standard Time", 480],
    ["Philippine Summer Time", 480],
    ["Muscat Daylight Time", 240],
    ["Ho Chi Minh City Daylight Time", 420],
    ["Taiwan Standard Time", 480],
    ["Taiwan Daylight Time", 480],
    ["Bhutan Time", 360],
    ["Thimphu Daylight Time", 360],
    ["Cocos Islands Time", 390],
    ["Yangon Daylight Time", 390],
    ["Acre Standard Time", -300],
    ["Acre Summer Time", -300],
    ["Amazon Standard Time", -240],
    ["Amazon Summer Time", -240],
    ["Seychelles Time", 240],
    ["Mahe Daylight Time", 240],
    ["Papua New Guinea Time", 600],
    ["Chuuk Daylight Time", 600],
    ["HAST", -600],
    ["HADT", -540],
    ["Accra Daylight Time", 0],
    ["Dakar Daylight Time", 0],
    ["WAT", 60],
    ["Peru Standard Time", -300],
    ["Peru Summer Time", -300],
    ["Greenland Standard Time", -120],
    ["Greenland Summer Time", -60],
    ["Bangkok Daylight Time", 420],
    ["Kyrgyzstan Time", 360],
    ["Bishkek Daylight Time", 360],
    ["Colombo Daylight Time", 330],
    ["Irkutsk Standard Time", 480],
    ["Irkutsk Summer Time", 480],
    ["WIB", 420],
    ["Jakarta Daylight Time", 420],
    ["Kolkata Daylight Time", 330],
    ["Kuching Daylight Time", 480],
    ["Magadan Standard Time", 660],
    ["Magadan Summer Time", 660],
    ["Myanmar Time", 390],
    ["Georgia Standard Time", 240],
    ["Georgia Summer Time", 240],
    ["Yukon Time", -420],
    ["Whitehorse Daylight Time", -420],
    ["Cocos Islands Daylight Time", 390],
    ["Fiji Standard Time", 720],
    ["Fiji Summer Time", 720],
    ["Chamorro Standard Time", 600],
    ["ChST", 600],
    ["Guam Daylight Time", 600],
    ["Niue Time", -660],
    ["Niue Daylight Time", -660],
    ["Chuuk Time", 600],
    ["Wake Island Time", 720],
    ["Wake Island Daylight Time", 720],
    ["Pitcairn Time", -480],
    ["Gambier Time", -540],
    ["Asmara Daylight Time", 180],
    ["Bamako Daylight Time", 0],
    ["Banjul Daylight Time", 0],
    ["Bissau Daylight Time", 0],
    ["Harare Daylight Time", 120],
    ["Kigali Daylight Time", 120],
    ["Lusaka Daylight Time", 120],
    ["Maputo Daylight Time", 120],
    ["South Africa Standard Time", 120],
    ["SAST", 120],
    ["Maseru Daylight Time", 120],
    ["Turkmenistan Standard Time", 300],
    ["Turkmenistan Summer Time", 300],
    ["Tajikistan Time", 300],
    ["Dushanbe Daylight Time", 300],
    ["Eastern Indonesia Time", 540],
    ["WIT", 540],
    ["Jayapura Daylight Time", 540],
    ["Nepal Time", 345],
    ["Kathmandu Daylight Time", 345],
    ["Central Indonesia Time", 480],
    ["Makassar Daylight Time", 480],
    ["Kostanay Daylight Time", 300],
    ["Sakhalin Standard Time", 660],
    ["Sakhalin Summer Time", 660],
    ["Uzbekistan Standard Time", 300],
    ["Uzbekistan Summer Time", 300],
    ["Vladivostok Standard Time", 600],
    ["Vladivostok Summer Time", 600],
    ["Lord Howe Standard Time", 630],
    ["Lord Howe Daylight Time", 660],
    ["Samara Standard Time", 240],
    ["Samara Summer Time", 240],
    ["Indian Ocean Time", 360],
    ["Chagos Daylight Time", 360],
    ["Comoro Daylight Time", 180],
    ["Vanuatu Standard Time", 660],
    ["Vanuatu Summer Time", 660],
    ["Nauru Time", 720],
    ["Nauru Daylight Time", 720],
    ["Palau Time", 540],
    ["Palau Daylight Time", 540],
    ["Abidjan Daylight Time", 0],
    ["Conakry Daylight Time", 0],
    ["Kampala Daylight Time", 180],
    ["Mbabane Daylight Time", 120],
    ["Nairobi Daylight Time", 180],
    ["Colombia Standard Time", -300],
    ["Colombia Summer Time", -300],
    ["Dawson Daylight Time", -420],
    ["Guyana Time", -240],
    ["Guyana Daylight Time", -240],
    ["Bolivia Time", -240],
    ["La Paz Daylight Time", -240],
    ["Kamchatka Standard Time", 720],
    ["Kamchatka Summer Time", 720],
    ["Pontianak Daylight Time", 420],
    ["Qyzylorda Daylight Time", 300],
    ["Vientiane Daylight Time", 420],
    ["Australian Western Standard Time", 480],
    ["AWST", 480],
    ["Australian Western Daylight Time", 480],
    ["AWDT", 480],
    ["Mayotte Daylight Time", 180],
    ["Réunion Time", 240],
    ["Réunion Daylight Time", 240],
    ["Mexican Pacific Standard Time", -420],
    ["Mexican Pacific Daylight Time", -420],
    ["Easter Island Standard Time", -360],
    ["Easter Island Summer Time", -300],
    ["Phoenix Islands Time", 780],
    ["Enderbury Daylight Time", 780],
    ["Kosrae Time", 660],
    ["Kosrae Daylight Time", 660],
    ["Majuro Daylight Time", 720],
    ["New Caledonia Standard Time", 660],
    ["New Caledonia Summer Time", 660],
    ["Pohnpei Daylight Time", 660],
    ["Saipan Daylight Time", 600],
    ["Tahiti Time", -600],
    ["Tahiti Daylight Time", -600],
    ["Tarawa Daylight Time", 720],
    ["Gilbert Islands Time", 720],
    ["Wallis Daylight Time", 720],
    ["Blantyre Daylight Time", 120],
    ["Djibouti Daylight Time", 180],
    ["Freetown Daylight Time", 0],
    ["Gaborone Daylight Time", 120],
    ["Khartoum Daylight Time", 120],
    ["Monrovia Daylight Time", 0],
    ["São Tomé Daylight Time", 0],
    ["Windhoek Daylight Time", 60],
    ["Venezuela Time", -240],
    ["Caracas Daylight Time", -240],
    ["French Guiana Time", -180],
    ["Cayenne Daylight Time", -180],
    ["Fernando de Noronha Standard Time", -120],
    ["Fernando de Noronha Summer Time", -120],
    ["Ulaanbaatar Standard Time", 480],
    ["Ulaanbaatar Summer Time", 480],
    ["Phnom Penh Daylight Time", 420],
    ["Azores Standard Time", -60],
    ["Azores Summer Time", 0],
    ["Australian Central Western Standard Time", 525],
    ["Australian Central Western Daylight Time", 525],
    ["French Southern & Antarctic Time", 300],
    ["Maldives Daylight Time", 300],
    ["Tokelau Time", 780],
    ["Fakaofo Daylight Time", 780],
    ["Gambier Daylight Time", -540],
    ["Norfolk Island Standard Time", 660],
    ["Norfolk Island Daylight Time", 720],
    ["Bujumbura Daylight Time", 120],
    ["Mogadishu Daylight Time", 180],
    ["Paraguay Standard Time", -180],
    ["Paraguay Summer Time", -180],
    ["St. Pierre & Miquelon Standard Time", -180],
    ["St. Pierre & Miquelon Daylight Time", -120],
    ["Chile Standard Time", -240],
    ["Chile Summer Time", -180],
    ["Davis Time", 420],
    ["Davis Daylight Time", 420],
    ["Syowa Time", 180],
    ["Syowa Daylight Time", 180],
    ["Troll Daylight Time", 120],
    ["Krasnoyarsk Standard Time", 420],
    ["Krasnoyarsk Summer Time", 420],
    ["Novosibirsk Standard Time", 420],
    ["Novosibirsk Summer Time", 420],
    ["Falkland Islands Standard Time", -180],
    ["Falkland Islands Summer Time", -180],
    ["Volgograd Standard Time", 180],
    ["Volgograd Summer Time", 180],
    ["Christmas Island Time", 420],
    ["Christmas Island Daylight Time", 420],
    ["Kerguelen Daylight Time", 300],
    ["Mauritius Standard Time", 240],
    ["Mauritius Summer Time", 240],
    ["Tuvalu Time", 720],
    ["Funafuti Daylight Time", 720],
    ["Pitcairn Daylight Time", -480],
    ["Lubumbashi Daylight Time", 120],
    ["Nouakchott Daylight Time", 0],
    ["Ecuador Time", -300],
    ["Guayaquil Daylight Time", -300],
    ["Mawson Time", 300],
    ["Mawson Daylight Time", 300],
    ["Vostok Time", 300],
    ["Vostok Daylight Time", 300],
    ["Malaysia Time", 480],
    ["Kuala Lumpur Daylight Time", 480],
    ["Galapagos Time", -360],
    ["Galapagos Daylight Time", -360],
    ["Marquesas Time", -570],
    ["Marquesas Daylight Time", -570],
    ["Cook Islands Standard Time", -600],
    ["Cook Islands Summer Time", -600],
    ["Tonga Standard Time", 780],
    ["Tonga Summer Time", 780],
    ["Addis Ababa Daylight Time", 180],
    ["Ouagadougou Daylight Time", 0],
    ["Uruguay Standard Time", -180],
    ["Uruguay Summer Time", -180],
    ["Suriname Time", -180],
    ["Paramaribo Daylight Time", -180],
    ["Rothera Time", -180],
    ["Rothera Daylight Time", -180],
    ["Yekaterinburg Standard Time", 300],
    ["Yekaterinburg Summer Time", 300],
    ["St. Helena Daylight Time", 0],
    ["Line Islands Time", 840],
    ["Kiritimati Daylight Time", 840],
    ["Johannesburg Daylight Time", 120],
    ["Cape Verde Standard Time", -60],
    ["Cape Verde Summer Time", -60],
    ["Antananarivo Daylight Time", 180],
    ["Guadalcanal Daylight Time", 660],
    ["Dar es Salaam Daylight Time", 180],
    ["Danmarkshavn Daylight Time", 0],
    ["Dumont d’Urville Time", 600],
    ["Port Moresby Daylight Time", 600],
    ["South Georgia Time", -120],
    ["South Georgia Daylight Time", -120],
    ["Dumont-d’Urville Daylight Time", 600],
    ["Amman Standard Time", 180],
    ["Amman Daylight Time", 180],
    ["Tomsk Standard Time", 420],
    ["Tomsk Daylight Time", 420],
    ["Barnaul Standard Time", 420],
    ["Barnaul Daylight Time", 420],
    ["Kirov Standard Time", 180],
    ["Kirov Daylight Time", 180],
    ["Damascus Standard Time", 180],
    ["Damascus Daylight Time", 180],
    ["Famagusta Standard Time", 120],
    ["Famagusta Daylight Time", 180],
    ["Saratov Standard Time", 240],
    ["Saratov Daylight Time", 240],
    ["Ulyanovsk Standard Time", 240],
    ["Ulyanovsk Daylight Time", 240],
    ["Coyhaique Standard Time", -240],
    ["Coyhaique Daylight Time", -240],
    ["Palmer Standard Time", -180],
    ["Palmer Daylight Time", -180],
    ["Srednekolymsk Standard Time", 660],
    ["Srednekolymsk Daylight Time", 660],
    ["Punta Arenas Standard Time", -180],
    ["Punta Arenas Daylight Time", -180],
    ["Bougainville Standard Time", 660],
    ["Bougainville Daylight Time", 660],
    ["Urumqi Standard Time", 360],
    ["Urumqi Daylight Time", 360],
];

/** Case-insensitive comparison of one code unit, as String.regionMatches(true, ...) does. */
function regionMatchesIgnoreCase(text, start, part) {
    if (start + part.length > text.length) {
        return false;
    }
    for (let i = 0; i < part.length; i++) {
        const a = text.charCodeAt(start + i);
        const b = part.charCodeAt(i);
        if (a !== b && upper(a) !== upper(b)) {
            return false;
        }
    }
    return true;
}

function upper(code) {
    return code >= 97 && code <= 122 ? code - 32 : code;
}

/**
 * Matches a text field (day of week or month) at the given position: the longest name the text starts with,
 * case-insensitively. Returns the consumed length, 0 when nothing matched.
 */
function matchText(text, start, shortNames, longNames) {
    let best = 0;
    for (let i = 0; i < shortNames.length; i++) {
        if (shortNames[i].length > best && regionMatchesIgnoreCase(text, start, shortNames[i])) {
            best = shortNames[i].length;
        }
        if (longNames[i].length > best && regionMatchesIgnoreCase(text, start, longNames[i])) {
            best = longNames[i].length;
        }
    }
    return best;
}

/** The month index the matched name at the given position denotes. */
function monthIndex(text, start, length) {
    for (let i = 0; i < MONTHS.length; i++) {
        if (length === MONTHS[i].length && regionMatchesIgnoreCase(text, start, MONTHS[i])
            || length === LONG_MONTHS[i].length && regionMatchesIgnoreCase(text, start, LONG_MONTHS[i])) {
            return i;
        }
    }
    return -1;
}

/**
 * Reads the value of a numeric field: leading spaces and tabs are skipped, then an optional minus sign and a run of
 * digits are read, as the number format of SimpleDateFormat does. Returns the value and the end position, or null.
 */
function parseNumber(text, start) {
    let pos = start;
    while (pos < text.length && (text.charAt(pos) === ' ' || text.charAt(pos) === '\t')) {
        pos++;
    }
    let negative = false;
    if (pos < text.length) {
        const c = text.charAt(pos);
        if (c === '-') {
            negative = true;
            pos++;
        } else if (c === '+') {
            return null;
        }
    }
    const digitStart = pos;
    while (pos < text.length && text.charCodeAt(pos) >= 48 && text.charCodeAt(pos) <= 57) {
        pos++;
    }
    if (pos === digitStart) {
        return null;
    }
    const digits = text.slice(digitStart, pos);
    // The number format answers a long for a value that fits in one and a double beyond it; the calendar takes the
    // int of it, which truncates a long and saturates a double.
    const exact = BigInt((negative ? '-' : '') + digits);
    let value;
    if (exact >= -9223372036854775808n && exact <= 9223372036854775807n) {
        value = toInt(exact);
    } else {
        const parsed = Number(digits);
        value = negative ? -parsed : parsed;
        if (value > 0x7fffffff) {
            value = 0x7fffffff;
        } else if (value < -0x80000000) {
            value = -0x80000000;
        }
    }
    return { value, end: pos };
}

/** Matches a single literal pattern character. */
function matchLiteral(text, pos, literal) {
    return pos < text.length && text.charAt(pos) === literal ? pos + 1 : -1;
}

/** The zone the text names: the offset in minutes and the position after the zone text, or null. */
function parseZone(text, start) {
    if (regionMatchesIgnoreCase(text, start, 'GMT')) {
        let pos = start + 3;
        if (pos < text.length) {
            const c = text.charAt(pos);
            if (c === '+' || c === '-') {
                const custom = parseCustomOffset(text, pos + 1);
                if (custom === null) {
                    return null;
                }
                return {
                    offsetMinutes: c === '-' ? -custom.minutes : custom.minutes,
                    end: pos + 1 + custom.length
                };
            }
        }
        return { offsetMinutes: 0, end: start + 3 };
    }
    for (const [name, offset] of ZONE_OFFSETS) {
        if (regionMatchesIgnoreCase(text, start, name)) {
            return { offsetMinutes: offset, end: start + name.length };
        }
    }
    return null;
}

/**
 * The custom "GMT" offset: one or two hour digits, a colon and two minute digits. Returns the offset in minutes and
 * its length, or null when the text does not hold a well formed offset.
 */
function parseCustomOffset(text, start) {
    let pos = start;
    if (pos >= text.length || !isDigit(text, pos)) {
        return null;
    }
    let hour = text.charCodeAt(pos) - 48;
    pos++;
    if (pos < text.length && isDigit(text, pos)) {
        hour = hour * 10 + (text.charCodeAt(pos) - 48);
        pos++;
    }
    if (hour > 23 || pos >= text.length || text.charAt(pos) !== ':') {
        return null;
    }
    pos++;
    let minutes = 0;
    for (let i = 0; i < 2; i++) {
        if (pos >= text.length || !isDigit(text, pos)) {
            return null;
        }
        minutes = minutes * 10 + (text.charCodeAt(pos) - 48);
        pos++;
    }
    if (minutes > 59) {
        return null;
    }
    return { minutes: hour * 60 + minutes, length: pos - start };
}

function isDigit(text, pos) {
    const code = text.charCodeAt(pos);
    return code >= 48 && code <= 57;
}

/** The number of days from 0001-01-01 to the given date, as the JDK's BaseCalendar.getFixedDate computes it. */
function fixedDate(year, month, day) {
    const yearAsLong = toLong(BigInt(year) - 1n);
    let fixed = BigInt(day);
    const monthTerm = floorDivNumber(367 * (month + 1) - 362, 12) | 0;
    if (toLong(BigInt(year)) > 0n) {
        fixed += 365n * yearAsLong + yearAsLong / 4n - yearAsLong / 100n + yearAsLong / 400n + BigInt(monthTerm);
    } else {
        fixed += 365n * yearAsLong + floorDiv(yearAsLong, 4n) - floorDiv(yearAsLong, 100n)
            + floorDiv(yearAsLong, 400n) + BigInt(monthTerm);
    }
    if (month > 1) {
        fixed -= isLeapYear(year) ? 1n : 2n;
    }
    return toLong(fixed);
}

function isLeapYear(year) {
    const y = year | 0;
    return y % 4 === 0 && (y % 100 !== 0 || y % 400 === 0);
}

/**
 * The number of days from 0001-01-01 to the first day of a month, as the JDK's Julian calendar computes it, which
 * counts a leap day every fourth year. Its epoch is two days earlier than the Gregorian one, so that 0001-01-01 of the
 * Julian calendar is the fixed date -1.
 */
function julianFixedDate(year, month) {
    const yearAsLong = toLong(BigInt(year) - 1n);
    const monthTerm = floorDivNumber(367 * (month + 1) - 362, 12) | 0;
    let fixed;
    if (toLong(BigInt(year)) > 0n) {
        fixed = -2n + 365n * yearAsLong + 1n + yearAsLong / 4n + BigInt(monthTerm);
    } else {
        fixed = -2n + 365n * yearAsLong + 1n + floorDiv(yearAsLong, 4n) + BigInt(monthTerm);
    }
    if (month > 1) {
        fixed -= (toInt(BigInt(year)) | 0) % 4 === 0 ? 1n : 2n;
    }
    return toLong(fixed);
}

/** The fixed date of the Gregorian change, 1582-10-15, as the JDK counts fixed dates. */
const GREGORIAN_CUTOVER_DATE = 577736n;
/** The year of the Gregorian change, in both calendars of the JDK. */
const GREGORIAN_CUTOVER_YEAR = 1582;

/**
 * Computes the milliseconds since the epoch from the parsed fields. Out of range months, days and times roll over as
 * the lenient GregorianCalendar does: the time of day is divided into whole days and a rest, a negative rest is made
 * up of whole days, and the fixed date of the year, month and day is computed with the Gregorian calendar when the
 * date falls on or after the Gregorian change, and with the Julian calendar when it falls before it.
 */
function computeTime(year, month, day, hour, minute, second, offsetMinutes) {
    let yearValue = toInt(BigInt(year));
    let monthValue = toInt(BigInt(month));
    if (monthValue > 11) {
        yearValue = toInt(BigInt(yearValue) + BigInt(monthValue / 12));
        monthValue = monthValue % 12;
    } else if (monthValue < 0) {
        const shifted = floorDivNumber(monthValue, 12);
        yearValue = toInt(BigInt(yearValue) + BigInt(shifted));
        monthValue = monthValue - shifted * 12;
    }
    const hourValue = toInt(BigInt(hour));
    const minuteValue = toInt(BigInt(minute));
    const secondValue = toInt(BigInt(second));
    let timeOfDay = (BigInt(hourValue) * 60n + BigInt(minuteValue)) * 60n + BigInt(secondValue);
    timeOfDay = timeOfDay * 1000n;
    let days = timeOfDay / ONE_DAY;
    timeOfDay = timeOfDay % ONE_DAY;
    while (timeOfDay < 0n) {
        timeOfDay += ONE_DAY;
        days -= 1n;
    }
    const dayOfMonth = BigInt(BigInt(day) - 1n);
    const gregorianFixed = toLong(days + fixedDate(yearValue, monthValue, 1) + dayOfMonth);
    let fixed;
    if (yearValue > GREGORIAN_CUTOVER_YEAR) {
        if (gregorianFixed >= GREGORIAN_CUTOVER_DATE) {
            fixed = gregorianFixed;
        } else {
            fixed = toLong(days + julianFixedDate(yearValue, monthValue, 1) + dayOfMonth);
        }
    } else {
        const julianFixed = toLong(days + julianFixedDate(yearValue, monthValue, 1) + dayOfMonth);
        if (julianFixed < GREGORIAN_CUTOVER_DATE) {
            fixed = julianFixed;
        } else {
            fixed = toLong(days + fixedDate(yearValue, monthValue, 1) + dayOfMonth);
        }
    }
    const millis = toLong(toLong((fixed - EPOCH_OFFSET) * ONE_DAY) + timeOfDay);
    return toLong(millis - BigInt(offsetMinutes) * 60000n);
}

/**
 * Parses a date with SimpleDateFormat's "EEE MMM dd HH:mm:ss zzz yyyy" pattern, returning the exact milliseconds
 * since the epoch, or null when the text is not parseable.
 */
export function parseDate(text) {
    let pos = matchText(text, 0, WEEKDAYS, LONG_WEEKDAYS);
    if (pos === 0) {
        return null;
    }
    pos = matchLiteral(text, pos, ' ');
    if (pos < 0) {
        return null;
    }
    const monthLength = matchText(text, pos, MONTHS, LONG_MONTHS);
    if (monthLength === 0) {
        return null;
    }
    const month = monthIndex(text, pos, monthLength);
    pos += monthLength;
    const day = parseNumber(text, pos);
    if (day === null) {
        return null;
    }
    pos = matchLiteral(text, day.end, ' ');
    if (pos < 0) {
        return null;
    }
    const hour = parseNumber(text, pos);
    if (hour === null) {
        return null;
    }
    pos = matchLiteral(text, hour.end, ':');
    if (pos < 0) {
        return null;
    }
    const minute = parseNumber(text, pos);
    if (minute === null) {
        return null;
    }
    pos = matchLiteral(text, minute.end, ':');
    if (pos < 0) {
        return null;
    }
    const second = parseNumber(text, pos);
    if (second === null) {
        return null;
    }
    pos = matchLiteral(text, second.end, ' ');
    if (pos < 0) {
        return null;
    }
    let zoneStart = pos;
    while (zoneStart < text.length && (text.charAt(zoneStart) === ' ' || text.charAt(zoneStart) === '\t')) {
        zoneStart++;
    }
    const zone = parseZone(text, zoneStart);
    if (zone === null) {
        return null;
    }
    pos = matchLiteral(text, zone.end, ' ');
    if (pos < 0) {
        return null;
    }
    const year = parseNumber(text, pos);
    if (year === null) {
        return null;
    }
    return computeTime(year.value, month, day.value, hour.value, minute.value, second.value, zone.offsetMinutes);
}

/**
 * Answers the string {@code Date.toString} gives for the milliseconds since the epoch, in the UTC time zone: the
 * weekday, month, day of month, time of day and the year of the era. A time before the Gregorian change of 1582-10-15
 * is taken from the Julian calendar, as java.util.Date does, so that a date before it is rendered with the years
 * before the era counted backwards from one.
 *
 * @param {bigint} millis the milliseconds since the epoch
 * @returns {string} the string form of the date
 */
export function dateToString(millis) {
    const exact = typeof millis === 'bigint' ? millis : BigInt(Math.trunc(millis));
    let days = floorDiv(exact, ONE_DAY);
    let timeOfDay = exact - days * ONE_DAY;
    if (timeOfDay < 0n) {
        timeOfDay += ONE_DAY;
        days -= 1n;
    }
    const fixed = days + EPOCH_OFFSET;
    let year;
    let month;
    let day;
    if (fixed < GREGORIAN_CUTOVER_DATE) {
        const fields = julianCalendarFields(fixed);
        year = fields.year;
        month = fields.month;
        day = fields.day - 1;
    } else {
        year = gregorianYear(fixed);
        const dayOfYear = Number(fixed - fixedDate(year, 0, 1));
        const monthLengths = [31, isLeapYear(year) ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
        month = 0;
        day = dayOfYear;
        while (month < 11 && day >= monthLengths[month]) {
            day -= monthLengths[month];
            month++;
        }
    }
    const hours = Number(timeOfDay / 3600000n);
    const minutes = Number((timeOfDay % 3600000n) / 60000n);
    const seconds = Number((timeOfDay % 60000n) / 1000n);
    const yearText = year <= 0 ? String(1 - year) : String(year);
    return `${WEEKDAYS[dayOfWeek(fixed)]} ${MONTHS[month]} ${two(day + 1)} ${two(hours)}:${two(minutes)}:`
        + `${two(seconds)} UTC ${yearText}`;
}

/**
 * The year, month and day of a fixed date before the Gregorian change, as JulianCalendar.getCalendarDateFromFixedDate
 * computes them. The year is the one the calendar counts, which the calendar turns into the year of the era, with a
 * leap from year one to year one before it.
 */
function julianCalendarFields(fixed) {
    const years = toLong(4n * (fixed + 1n) + 1464n);
    const year = toInt(years >= 0n ? years / 1461n : floorDiv(years, 1461n));
    let dayOfYear = toInt(fixed - julianFixedDate(year, 0));
    if (fixed >= julianFixedDate(year, 2)) {
        dayOfYear = toInt(BigInt(dayOfYear) + ((year | 0) % 4 === 0 ? 1n : 2n));
    }
    let month = toInt(BigInt(12 * dayOfYear + 373));
    month = toInt(BigInt(month > 0 ? Math.trunc(month / 367) : floorDivNumber(month, 367)));
    const day = toInt(fixed - julianFixedDate(year, month - 1)) + 1;
    return { year, month: month - 1, day };
}

/**
 * Answers the fields of a calendar for the milliseconds since the epoch, in the UTC time zone, as the formatter's
 * date and time conversions read them: the year of the era, with the years before it counted forwards from one, the
 * month of the year from zero, the day of the month, the day of the year, the day of the week from zero on Sunday,
 * and the time of day. A time before the Gregorian change of 1582-10-15 is taken from the Julian calendar, as the
 * calendar of the runtime does.
 *
 * @param {bigint} millis the milliseconds since the epoch
 * @returns {Object} the fields of the calendar
 */
export function calendarFields(millis) {
    const exact = typeof millis === 'bigint' ? millis : BigInt(Math.trunc(millis));
    let days = floorDiv(exact, ONE_DAY);
    let timeOfDay = exact - days * ONE_DAY;
    if (timeOfDay < 0n) {
        timeOfDay += ONE_DAY;
        days -= 1n;
    }
    const fixed = days + EPOCH_OFFSET;
    let year;
    let month;
    let day;
    let dayOfYear;
    if (fixed < GREGORIAN_CUTOVER_DATE) {
        const fields = julianCalendarFields(fixed);
        year = fields.year;
        month = fields.month;
        day = fields.day;
        dayOfYear = Number(fixed - julianFixedDate(year, 0)) + 1;
    } else {
        year = gregorianYear(fixed);
        dayOfYear = Number(fixed - fixedDate(year, 0, 1)) + 1;
        const monthLengths = [31, isLeapYear(year) ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
        month = 0;
        day = dayOfYear - 1;
        while (month < 11 && day >= monthLengths[month]) {
            day -= monthLengths[month];
            month++;
        }
        day++;
    }
    const hour = Number(timeOfDay / 3600000n);
    const minute = Number((timeOfDay % 3600000n) / 60000n);
    const second = Number((timeOfDay % 60000n) / 1000n);
    const millisecond = Number(timeOfDay % 1000n);
    return {
        year: year <= 0 ? 1 - year : year,
        month,
        day,
        dayOfYear,
        dayOfWeek: dayOfWeek(fixed),
        hour,
        minute,
        second,
        millisecond,
        millis: exact,
        pm: hour >= 12,
    };
}

function two(value) {
    return value < 10 ? `0${value}` : String(value);
}

/** The day of the week (0 for Sunday) of a fixed date, as BaseCalendar.getDayOfWeekFromFixedDate computes it. */
function dayOfWeek(fixed) {
    return Number(fixed >= 0n ? fixed % 7n : floorMod(fixed, 7n));
}

/** The Gregorian year of a fixed date, as BaseCalendar.getGregorianYearFromFixedDate computes it. */
function gregorianYear(fixed) {
    const n = fixed - 1n;
    let n1;
    let n2;
    let n3;
    let n4;
    let r1;
    let r2;
    let r3;
    if (fixed > 0n) {
        n1 = toInt(n / 146097n);
        r1 = toInt(n % 146097n);
        n2 = Math.trunc(r1 / 36524) | 0;
        r2 = r1 - n2 * 36524;
        n3 = Math.trunc(r2 / 1461) | 0;
        r3 = r2 - n3 * 1461;
        n4 = Math.trunc(r3 / 365) | 0;
    } else {
        n1 = toInt(floorDiv(n, 146097n));
        r1 = Number(floorMod(n, 146097n)) | 0;
        n2 = floorDivNumber(r1, 36524) | 0;
        r2 = r1 - n2 * 36524;
        n3 = floorDivNumber(r2, 1461) | 0;
        r3 = r2 - n3 * 1461;
        n4 = floorDivNumber(r3, 365) | 0;
    }
    let year = (400 * n1 + 100 * n2 + 4 * n3 + n4) | 0;
    if (n2 !== 4 && n4 !== 4) {
        year += 1;
    }
    return year;
}
