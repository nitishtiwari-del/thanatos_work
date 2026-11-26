/*
 *  Copyright 2014 Paul Querna
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

package com.github.pquerna.otp.internal;

import com.github.pquerna.otp.OtpException;
import java.awt.image.BufferedImage;
import java.awt.image.WritableRaster;

/**
 * QR code images, as the Go {@code github.com/boombuler/barcode} package draws them.
 */
public final class Qr {

    /** The sample of a light pixel of the sixteen bit gray image the Go library returns. */
    private static final int LIGHT = 0xFFFF;

    /** The sample of a dark pixel. */
    private static final int DARK = 0x0000;

    private Qr() {
    }

    /**
     * Encodes content as a QR code and scales it to an image of the given size.
     *
     * <p>The symbol is drawn with the largest whole number of pixels per module that fits into the
     * image and is centred in it, which is what {@code barcode.Scale} does.
     *
     * @param content the text to encode
     * @param width the width of the image in pixels
     * @param height the height of the image in pixels
     * @return the image, with the sample zero for the dark pixels and 0xFFFF for the light ones
     * @throws OtpException when the content is too long, or the image is smaller than the symbol
     */
    public static BufferedImage image(String content, int width, int height) throws OtpException {
        boolean[][] symbol = QrSymbol.encode(GoStrings.bytes(content));
        if (symbol == null) {
            throw new OtpException("No encoding found to encode " + GoStrconv.quote(content));
        }

        int dimension = symbol.length;
        int factor = (int) Math.min((double) width / dimension, (double) height / dimension);
        if (factor <= 0) {
            throw new OtpException("can not scale barcode to an image smaller than "
                    + dimension + "x" + dimension);
        }
        int offsetX = (width - dimension * factor) / 2;
        int offsetY = (height - dimension * factor) / 2;

        BufferedImage image = new BufferedImage(width, height, BufferedImage.TYPE_USHORT_GRAY);
        WritableRaster raster = image.getRaster();
        for (int y = 0; y < height; y++) {
            int row = Math.floorDiv(y - offsetY, factor);
            for (int x = 0; x < width; x++) {
                int column = Math.floorDiv(x - offsetX, factor);
                boolean dark = row >= 0 && row < dimension && column >= 0 && column < dimension
                        && symbol[row][column];
                raster.setSample(x, y, 0, dark ? DARK : LIGHT);
            }
        }
        return image;
    }
}
