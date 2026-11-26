/*
 * Copyright 2014 Paul Querna
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package com.github.pquerna.otp.internal;

import com.github.pquerna.otp.OtpException;

import java.awt.image.BufferedImage;

/**
 * Renders a QR code as an image of a requested size, the way the Go library
 * scales the symbol the {@code boombuler/barcode} module returns.
 */
public final class QrImage {

    /**
     * The gray value of a dark module.
     */
    private static final int DARK = 0;

    /**
     * The gray value of a light module and of the padding around the symbol.
     */
    private static final int LIGHT = 0xFFFF;

    private QrImage() {
    }

    /**
     * Renders content as a QR code image.
     *
     * @param content the content to encode
     * @param width the width of the image in pixels
     * @param height the height of the image in pixels
     * @return the image
     * @throws OtpException when the content fits no QR code, or the image is
     *         smaller than the symbol, with Go's error text
     */
    public static BufferedImage image(String content, int width, int height) throws OtpException {
        QrCode code = QrCode.encode(content);
        return scale(code, width, height);
    }

    /**
     * Scales a QR code to fill an image as far as it fits, centered, with light
     * padding around it.
     *
     * @param code the QR code to scale
     * @param width the width of the image in pixels
     * @param height the height of the image in pixels
     * @return the image
     * @throws OtpException when the image is smaller than the symbol, with
     *         Go's error text
     */
    private static BufferedImage scale(QrCode code, int width, int height) throws OtpException {
        int dx = code.size();
        int dy = code.size();
        int mx = width / dx;
        int my = height / dy;
        if (mx < 1 || my < 1) {
            throw new OtpException(
                    "can not scale barcode to an image smaller than " + dx + "x" + dy);
        }
        int scale = Math.min(mx, my);
        int offsetX = (width - dx * scale) / 2;
        int offsetY = (height - dy * scale) / 2;
        BufferedImage image = new BufferedImage(width, height, BufferedImage.TYPE_USHORT_GRAY);
        java.awt.image.WritableRaster raster = image.getRaster();
        for (int y = 0; y < height; y++) {
            for (int x = 0; x < width; x++) {
                int sx = (x - offsetX) / scale;
                int sy = (y - offsetY) / scale;
                boolean inside = x >= offsetX && y >= offsetY && sx >= 0 && sy >= 0
                        && sx < dx && sy < dy;
                int value = LIGHT;
                if (inside && code.dark(sx, sy)) {
                    value = DARK;
                }
                raster.setSample(x, y, 0, value);
            }
        }
        return image;
    }
}
