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

/**
 * The tables ISO 18004 defines for error correction level M, and the alphabet
 * of the alphanumeric mode, as the Go {@code boombuler/barcode} module holds
 * them.
 */
public final class QrTables {

    /**
     * For each version: the error correction codewords per block, then the
     * number of blocks and the data codewords in each.
     */
    static final int[][][] EC_M = new int[][][]{
            /*  1 */ {{10}, {1, 16}},
            /*  2 */ {{16}, {1, 28}},
            /*  3 */ {{26}, {1, 44}},
            /*  4 */ {{18}, {2, 32}},
            /*  5 */ {{24}, {2, 43}},
            /*  6 */ {{16}, {4, 27}},
            /*  7 */ {{18}, {4, 31}},
            /*  8 */ {{22}, {2, 38}, {2, 39}},
            /*  9 */ {{22}, {3, 36}, {2, 37}},
            /* 10 */ {{26}, {4, 43}, {1, 44}},
            /* 11 */ {{30}, {1, 50}, {4, 51}},
            /* 12 */ {{22}, {6, 36}, {2, 37}},
            /* 13 */ {{22}, {8, 37}, {1, 38}},
            /* 14 */ {{24}, {4, 40}, {5, 41}},
            /* 15 */ {{24}, {5, 41}, {5, 42}},
            /* 16 */ {{28}, {7, 45}, {3, 46}},
            /* 17 */ {{28}, {10, 46}, {1, 47}},
            /* 18 */ {{26}, {9, 43}, {4, 44}},
            /* 19 */ {{26}, {3, 44}, {11, 45}},
            /* 20 */ {{26}, {3, 41}, {13, 42}},
            /* 21 */ {{26}, {17, 42}},
            /* 22 */ {{28}, {17, 46}},
            /* 23 */ {{28}, {4, 47}, {14, 48}},
            /* 24 */ {{28}, {6, 45}, {14, 46}},
            /* 25 */ {{28}, {8, 47}, {13, 48}},
            /* 26 */ {{28}, {19, 46}, {4, 47}},
            /* 27 */ {{28}, {22, 45}, {3, 46}},
            /* 28 */ {{28}, {3, 45}, {23, 46}},
            /* 29 */ {{28}, {21, 45}, {7, 46}},
            /* 30 */ {{28}, {19, 47}, {10, 48}},
            /* 31 */ {{28}, {2, 46}, {29, 47}},
            /* 32 */ {{28}, {10, 46}, {23, 47}},
            /* 33 */ {{28}, {14, 46}, {21, 47}},
            /* 34 */ {{28}, {14, 46}, {23, 47}},
            /* 35 */ {{28}, {12, 47}, {26, 48}},
            /* 36 */ {{28}, {6, 47}, {34, 48}},
            /* 37 */ {{28}, {29, 46}, {14, 47}},
            /* 38 */ {{28}, {13, 46}, {32, 47}},
            /* 39 */ {{28}, {40, 47}, {7, 48}},
            /* 40 */ {{28}, {18, 47}, {31, 48}},
    };

    /**
     * The centre of every alignment pattern for each version.
     */
    static final int[][] ALIGN = new int[][]{
            /*  1 */ {},
            /*  2 */ {6, 18},
            /*  3 */ {6, 22},
            /*  4 */ {6, 26},
            /*  5 */ {6, 30},
            /*  6 */ {6, 34},
            /*  7 */ {6, 22, 38},
            /*  8 */ {6, 24, 42},
            /*  9 */ {6, 26, 46},
            /* 10 */ {6, 28, 50},
            /* 11 */ {6, 30, 54},
            /* 12 */ {6, 32, 58},
            /* 13 */ {6, 34, 62},
            /* 14 */ {6, 26, 46, 66},
            /* 15 */ {6, 26, 48, 70},
            /* 16 */ {6, 26, 50, 74},
            /* 17 */ {6, 30, 54, 78},
            /* 18 */ {6, 30, 56, 82},
            /* 19 */ {6, 30, 58, 86},
            /* 20 */ {6, 34, 62, 90},
            /* 21 */ {6, 28, 50, 72, 94},
            /* 22 */ {6, 26, 50, 74, 98},
            /* 23 */ {6, 30, 54, 78, 102},
            /* 24 */ {6, 28, 54, 80, 106},
            /* 25 */ {6, 32, 58, 84, 110},
            /* 26 */ {6, 30, 58, 86, 114},
            /* 27 */ {6, 34, 62, 90, 118},
            /* 28 */ {6, 26, 50, 74, 98, 122},
            /* 29 */ {6, 30, 54, 78, 102, 126},
            /* 30 */ {6, 26, 52, 78, 104, 130},
            /* 31 */ {6, 30, 56, 82, 108, 134},
            /* 32 */ {6, 34, 60, 86, 112, 138},
            /* 33 */ {6, 30, 58, 86, 114, 142},
            /* 34 */ {6, 34, 62, 90, 118, 146},
            /* 35 */ {6, 30, 54, 78, 102, 126, 150},
            /* 36 */ {6, 24, 50, 76, 102, 128, 154},
            /* 37 */ {6, 28, 54, 80, 106, 132, 158},
            /* 38 */ {6, 32, 58, 84, 110, 136, 162},
            /* 39 */ {6, 26, 54, 82, 110, 138, 166},
            /* 40 */ {6, 30, 58, 86, 114, 142, 170},
    };

    /**
     * The alphabet of the alphanumeric mode.
     */
    static final String ALPHANUMERIC = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:";

    private QrTables() {
    }

    /**
     * Returns the number of data codewords a version holds.
     *
     * @param version the version, from 1 to 40
     * @return the number of data codewords
     */
    static int dataCodewords(int version) {
        int n = 0;
        for (int i = 1; i < QrTables.EC_M[version - 1].length; i++) {
            n += QrTables.EC_M[version - 1][i][0] * QrTables.EC_M[version - 1][i][1];
        }
        return n;
    }

    /**
     * Returns how many bits a character count takes.
     *
     * @param version the version
     * @param mode the mode: 1 numeric, 2 alphanumeric, 4 byte
     * @return the number of bits of the count
     */
    static int countBits(int version, int mode) {
        switch (mode) {
            case 1:
                return version < 10 ? 10 : version < 27 ? 12 : 14;
            case 2:
                return version < 10 ? 9 : version < 27 ? 11 : 13;
            default:
                return version < 10 ? 8 : 16;
        }
    }
}
