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
 *
 */

package com.github.pquerna.otp.internal;

import java.awt.image.BufferedImage;
import java.awt.image.WritableRaster;

/**
 * A QR code symbol, the barcode the boombuler barcode module builds: a square of modules with one
 * module per pixel, which {@link #scale(int, int)} blows up to an image of a given size.
 */
public final class QrCode {

    /** The value of a dark pixel, Go's {@code color.Black} as a 16 bit gray. */
    private static final int DARK = 0;

    /** The value of a light pixel, Go's {@code color.White} as a 16 bit gray. */
    private static final int LIGHT = 0xFFFF;

    private final boolean[] modules;
    private final int dimension;

    QrCode(boolean[] modules, int dimension) {
        this.modules = modules;
        this.dimension = dimension;
    }

    /**
     * Returns the width and height of the symbol in modules.
     *
     * @return the number of modules on a side
     */
    public int dimension() {
        return dimension;
    }

    /**
     * Reports whether a module of the symbol is dark.
     *
     * @param x the column of the module
     * @param y the row of the module
     * @return whether the module is dark
     */
    public boolean get(int x, int y) {
        return modules[y * dimension + x];
    }

    /**
     * Scales the symbol into a gray image of the given size, as {@code barcode.Scale} does: the
     * symbol is drawn with the largest whole number of pixels per module that fits and is centred
     * in the image, with the rest of it left light.
     *
     * @param width the width of the image in pixels
     * @param height the height of the image in pixels
     * @return the image
     * @throws GoException if the image is too small to hold the symbol
     */
    public BufferedImage scale(int width, int height) throws GoException {
        int factor = (int) Math.min((double) width / (double) dimension,
                (double) height / (double) dimension);
        if (factor <= 0) {
            throw new GoException("can not scale barcode to an image smaller than "
                    + dimension + "x" + dimension);
        }
        int offsetX = (width - dimension * factor) / 2;
        int offsetY = (height - dimension * factor) / 2;

        BufferedImage image = new BufferedImage(width, height, BufferedImage.TYPE_USHORT_GRAY);
        WritableRaster raster = image.getRaster();
        for (int y = 0; y < height; y++) {
            for (int x = 0; x < width; x++) {
                raster.setSample(x, y, 0, at(x, y, factor, offsetX, offsetY) ? DARK : LIGHT);
            }
        }
        return image;
    }

    /** Reports whether the pixel of a scaled image is dark. */
    private boolean at(int x, int y, int factor, int offsetX, int offsetY) {
        if (x < offsetX || y < offsetY) {
            return false;
        }
        int column = (x - offsetX) / factor;
        int row = (y - offsetY) / factor;
        if (column < dimension && row < dimension) {
            return get(column, row);
        }
        return false;
    }
}
