/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * This file was originally based on Apache CXF's
 * {@code org.apache.cxf.attachment.ContentDisposition} and
 * {@code org.apache.cxf.attachment.Rfc5987Util}, which are licensed under the
 * same terms.
 */
package org.apache.tika.server.core.web;

import java.io.ByteArrayOutputStream;
import java.io.UnsupportedEncodingException;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * The value of a {@code Content-Disposition} header: the disposition type and
 * the parameters that it names. A file name that the header names in the
 * extended form is read with the character set that the form names, and one
 * that it names with character references is read with the characters that
 * they stand for.
 */
public final class TikaContentDisposition {

    private static final Pattern HEADER_PARAMETERS =
            Pattern.compile("[\\w-]++( )?\\*?=( )?((\"[^\"]++\")|([^;]+))");

    private static final Pattern EXTENDED_PARAMETER =
            Pattern.compile("(?i)(UTF-8|ISO-8859-1)''((?:%[0-9a-f]{2}|\\S)+)");

    private static final Pattern CHARACTER_REFERENCE = Pattern.compile("&#[0-9]{4};|\\S");

    private static final Pattern ENCODED_VALUE = Pattern.compile("%[0-9a-fA-F]{2}|\\S");

    private final String value;

    private String type;

    private final Map<String, String> parameters = new LinkedHashMap<>();

    /**
     * Reads the value of a {@code Content-Disposition} header.
     *
     * @param value the value of the header, {@code null} for none
     */
    public TikaContentDisposition(String value) {
        this.value = value;
        if (value == null) {
            return;
        }
        String content = value;
        int endOfType = content.indexOf(';');
        if (endOfType > 0 && content.indexOf('=') >= endOfType) {
            type = content.substring(0, endOfType).trim();
            content = content.substring(endOfType + 1);
        }
        String extendedFilename = null;
        Matcher parameters = HEADER_PARAMETERS.matcher(content);
        while (parameters.find()) {
            String parameterValue = "";
            String group = parameters.group().trim();
            int equals = group.indexOf('=');
            String name;
            if (equals > 0) {
                name = group.substring(0, equals).trim();
                if (equals + 1 != group.length()) {
                    parameterValue = group.substring(equals + 1).trim().replace("\"", "");
                }
            } else {
                name = group;
            }
            if ("filename*".equalsIgnoreCase(name)) {
                try {
                    Matcher extended = EXTENDED_PARAMETER.matcher(parameterValue);
                    if (extended.matches()) {
                        extendedFilename = decode(extended.group(2), extended.group(1));
                        parameterValue = extendedFilename;
                    }
                } catch (UnsupportedEncodingException e) {
                    // the name stays as it was written
                }
            } else if ("filename".equalsIgnoreCase(name) && parameterValue.contains("&#")) {
                Matcher references = CHARACTER_REFERENCE.matcher(parameterValue);
                StringBuilder decoded = new StringBuilder();
                while (references.find()) {
                    String reference = references.group();
                    if (reference.startsWith("&#")) {
                        decoded.append(Character.toChars(Integer.parseInt(reference.substring(2, 6))));
                    } else {
                        decoded.append(reference.charAt(0));
                    }
                }
                if (decoded.length() > 0) {
                    parameterValue = decoded.toString();
                }
            }
            this.parameters.put(name.toLowerCase(), parameterValue);
        }
        if (extendedFilename != null) {
            this.parameters.put("filename", extendedFilename);
        }
    }

    /**
     * The disposition type: {@code attachment}, {@code form-data} and the
     * like.
     *
     * @return the type, {@code null} if the value names none
     */
    public String getType() {
        return type;
    }

    /**
     * The file name that the value names.
     *
     * @return the file name, {@code null} if the value names none
     */
    public String getFilename() {
        return parameters.get("filename");
    }

    /**
     * A parameter that the value names.
     *
     * @param name the name of the parameter, in lower case
     * @return the value of the parameter, {@code null} if the value names none
     */
    public String getParameter(String name) {
        return parameters.get(name);
    }

    /**
     * The parameters that the value names, their names in lower case.
     *
     * @return the parameters, never {@code null}
     */
    public Map<String, String> getParameters() {
        return Collections.unmodifiableMap(parameters);
    }

    @Override
    public String toString() {
        return value;
    }

    private static String decode(String value, String charset) throws UnsupportedEncodingException {
        Matcher encoded = ENCODED_VALUE.matcher(value);
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        while (encoded.find()) {
            String group = encoded.group();
            if (group.startsWith("%")) {
                bytes.write(Integer.parseInt(group.substring(1), 16));
            } else {
                bytes.write(group.charAt(0));
            }
        }
        return new String(bytes.toByteArray(), charset);
    }
}
