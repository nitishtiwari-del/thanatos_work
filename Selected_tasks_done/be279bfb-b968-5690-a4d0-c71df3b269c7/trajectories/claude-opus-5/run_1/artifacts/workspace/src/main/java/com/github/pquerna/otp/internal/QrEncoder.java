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

import com.google.zxing.common.reedsolomon.GenericGF;
import com.google.zxing.common.reedsolomon.ReedSolomonEncoder;
import com.google.zxing.qrcode.decoder.ErrorCorrectionLevel;
import com.google.zxing.qrcode.decoder.Version;

import java.util.OptionalLong;

/**
 * The QR code encoder of the boombuler barcode module, at the error correction level
 * {@code qr.M} and in the automatic mode {@code qr.Auto}: the content is encoded as a number if
 * it can be, else as alphanumeric text if it can be, else as the bytes it is made of.
 *
 * <p>The tables of the QR code standard and the Reed-Solomon arithmetic of the error correction
 * come from ZXing.</p>
 */
public final class QrEncoder {

    /** The characters of the alphanumeric mode, in the order of their values. */
    private static final String ALPHANUMERIC = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:";

    /** The mode indicator of the numeric mode. */
    private static final int NUMERIC_MODE = 1;

    /** The mode indicator of the alphanumeric mode. */
    private static final int ALPHANUMERIC_MODE = 2;

    /** The mode indicator of the byte mode. */
    private static final int BYTE_MODE = 4;

    /** The number of masks the standard defines. */
    private static final int MASKS = 8;

    /** The bits of the character count of the numeric mode, per group of versions. */
    private static final int[] NUMERIC_COUNT_BITS = {10, 12, 14};

    /** The bits of the character count of the alphanumeric mode, per group of versions. */
    private static final int[] ALPHANUMERIC_COUNT_BITS = {9, 11, 13};

    /** The bits of the character count of the byte mode, per group of versions. */
    private static final int[] BYTE_COUNT_BITS = {8, 16, 16};

    /** The penalty of a run of five or more modules of one colour. */
    private static final int PENALTY_RUN = 3;

    /** The penalty of a block of four modules of one colour. */
    private static final int PENALTY_BLOCK = 3;

    /** The penalty of a pattern that looks like a position detection pattern. */
    private static final int PENALTY_PATTERN = 40;

    /** The penalty of every five percent the dark modules stray from half of the symbol. */
    private static final int PENALTY_BALANCE = 10;

    private QrEncoder() {
    }

    /**
     * Encodes content as a QR code symbol.
     *
     * @param content the content to encode, as a byte string
     * @return the symbol
     * @throws GoException if no mode of the encoder can hold the content
     */
    public static QrCode encode(String content) throws GoException {
        Encoded encoded = encodeNumeric(content);
        if (encoded == null) {
            encoded = encodeAlphanumeric(content);
        }
        if (encoded == null) {
            encoded = encodeBytes(content);
        }
        if (encoded == null) {
            throw new GoException("No encoding found to encode \"" + content + "\"");
        }
        return render(encoded);
    }

    /** The bits of the encoded content, and the version of the symbol that holds them. */
    private static final class Encoded {

        private final int version;
        private final BitList bits;

        private Encoded(int version, BitList bits) {
            this.version = version;
            this.bits = bits;
        }
    }

    /** A growing list of bits, Go's {@code utils.BitList}. */
    private static final class BitList {

        private boolean[] bits = new boolean[64];
        private int length;

        private void addBit(boolean bit) {
            if (length == bits.length) {
                boolean[] grown = new boolean[bits.length * 2];
                System.arraycopy(bits, 0, grown, 0, bits.length);
                bits = grown;
            }
            bits[length] = bit;
            length++;
        }

        /** Adds the lowest {@code count} bits of a value, the most significant one first. */
        private void addBits(long value, int count) {
            for (int shift = count - 1; shift >= 0; shift--) {
                addBit(((value >> shift) & 1) == 1);
            }
        }

        private void addByte(int value) {
            addBits(value, 8);
        }

        private int length() {
            return length;
        }

        private boolean get(int index) {
            return bits[index];
        }
    }

    /** Encodes content as a number, as the numeric mode of the encoder does. */
    private static Encoded encodeNumeric(String content) {
        int contentBitCount = (content.length() / 3) * 10;
        switch (content.length() % 3) {
            case 1 -> contentBitCount += 4;
            case 2 -> contentBitCount += 7;
            default -> {
                // a whole number of groups of three digits
            }
        }
        int version = smallestVersion(NUMERIC_MODE, contentBitCount);
        if (version < 0) {
            return null;
        }
        BitList bits = new BitList();
        bits.addBits(NUMERIC_MODE, 4);
        bits.addBits(content.length(), charCountBits(NUMERIC_MODE, version));
        for (int pos = 0; pos < content.length(); pos += 3) {
            String group = content.substring(pos, Math.min(pos + 3, content.length()));
            OptionalLong value = GoNumbers.atoi(group);
            if (value.isEmpty() || value.getAsLong() < 0) {
                return null;
            }
            switch (group.length()) {
                case 3 -> bits.addBits(value.getAsLong(), 10);
                case 2 -> bits.addBits(value.getAsLong(), 7);
                default -> bits.addBits(value.getAsLong(), 4);
            }
        }
        addPaddingAndTerminator(bits, version);
        return new Encoded(version, bits);
    }

    /** Encodes content as alphanumeric text, as the alphanumeric mode of the encoder does. */
    private static Encoded encodeAlphanumeric(String content) {
        int contentBitCount = (content.length() / 2) * 11;
        if (content.length() % 2 == 1) {
            contentBitCount += 6;
        }
        int version = smallestVersion(ALPHANUMERIC_MODE, contentBitCount);
        if (version < 0) {
            return null;
        }
        BitList bits = new BitList();
        bits.addBits(ALPHANUMERIC_MODE, 4);
        bits.addBits(content.length(), charCountBits(ALPHANUMERIC_MODE, version));
        for (int pos = 0; pos < content.length(); pos += 2) {
            int first = ALPHANUMERIC.indexOf(content.charAt(pos));
            if (first < 0) {
                return null;
            }
            if (pos + 1 < content.length()) {
                int second = ALPHANUMERIC.indexOf(content.charAt(pos + 1));
                if (second < 0) {
                    return null;
                }
                bits.addBits(first * 45 + second, 11);
            } else {
                bits.addBits(first, 6);
            }
        }
        addPaddingAndTerminator(bits, version);
        return new Encoded(version, bits);
    }

    /** Encodes content as its bytes, as the byte mode of the encoder does. */
    private static Encoded encodeBytes(String content) {
        int version = smallestVersion(BYTE_MODE, content.length() * 8);
        if (version < 0) {
            return null;
        }
        BitList bits = new BitList();
        bits.addBits(BYTE_MODE, 4);
        bits.addBits(content.length(), charCountBits(BYTE_MODE, version));
        for (int i = 0; i < content.length(); i++) {
            bits.addByte(content.charAt(i));
        }
        addPaddingAndTerminator(bits, version);
        return new Encoded(version, bits);
    }

    /**
     * Terminates the bits of the content and fills the rest of the data codewords with the
     * padding bytes of the standard.
     */
    private static void addPaddingAndTerminator(BitList bits, int version) {
        int capacity = dataCodewords(version) * 8;
        for (int i = 0; i < 4 && bits.length() < capacity; i++) {
            bits.addBit(false);
        }
        while (bits.length() % 8 != 0) {
            bits.addBit(false);
        }
        for (int i = 0; bits.length() < capacity; i++) {
            bits.addByte(i % 2 == 0 ? 236 : 17);
        }
    }

    /**
     * Returns the smallest version whose data codewords can hold the content, or -1 if the
     * content does not fit any version.
     */
    private static int smallestVersion(int mode, int contentBitCount) {
        int bits = contentBitCount + 4;
        for (int version = 1; version <= 40; version++) {
            if (dataCodewords(version) * 8 >= bits + charCountBits(mode, version)) {
                return version;
            }
        }
        return -1;
    }

    /** Returns the number of bits the character count of a mode takes in a version. */
    private static int charCountBits(int mode, int version) {
        int group = version <= 9 ? 0 : version <= 26 ? 1 : 2;
        return switch (mode) {
            case NUMERIC_MODE -> NUMERIC_COUNT_BITS[group];
            case ALPHANUMERIC_MODE -> ALPHANUMERIC_COUNT_BITS[group];
            default -> BYTE_COUNT_BITS[group];
        };
    }

    /** Returns the number of codewords of a version that carry data rather than error correction. */
    private static int dataCodewords(int version) {
        Version info = Version.getVersionForNumber(version);
        Version.ECBlocks blocks = info.getECBlocksForLevel(ErrorCorrectionLevel.M);
        return info.getTotalCodewords() - blocks.getTotalECCodewords();
    }

    /**
     * Builds the symbol of the encoded content: the data is split into blocks, each block gets its
     * error correction codewords, the blocks are interleaved and written into the symbol, and the
     * mask with the lowest penalty is applied.
     */
    private static QrCode render(Encoded encoded) {
        int[] codewords = interleave(encoded);
        int dimension = Version.getVersionForNumber(encoded.version).getDimensionForVersion();

        QrMatrix best = null;
        int lowestPenalty = Integer.MAX_VALUE;
        for (int mask = 0; mask < MASKS; mask++) {
            QrMatrix matrix = new QrMatrix(dimension);
            matrix.embedPatterns(encoded.version);
            matrix.embedFormatInfo(mask);
            matrix.embedVersionInfo(encoded.version);
            matrix.embedData(codewords, mask);
            int penalty = matrix.penalty();
            if (penalty < lowestPenalty) {
                lowestPenalty = penalty;
                best = matrix;
            }
        }
        return best.toQrCode();
    }

    /**
     * Splits the data codewords into the blocks of the version, adds the error correction
     * codewords of every block, and interleaves them, as the standard prescribes.
     */
    private static int[] interleave(Encoded encoded) {
        Version info = Version.getVersionForNumber(encoded.version);
        Version.ECBlocks ecBlocks = info.getECBlocksForLevel(ErrorCorrectionLevel.M);
        int ecCodewords = ecBlocks.getECCodewordsPerBlock();

        int[] dataBytes = new int[encoded.bits.length() / 8];
        for (int i = 0; i < dataBytes.length; i++) {
            int value = 0;
            for (int bit = 0; bit < 8; bit++) {
                value = (value << 1) | (encoded.bits.get(i * 8 + bit) ? 1 : 0);
            }
            dataBytes[i] = value;
        }

        int blockCount = 0;
        for (Version.ECB ecb : ecBlocks.getECBlocks()) {
            blockCount += ecb.getCount();
        }
        int[][] data = new int[blockCount][];
        int[][] correction = new int[blockCount][];
        int block = 0;
        int offset = 0;
        int longest = 0;
        for (Version.ECB ecb : ecBlocks.getECBlocks()) {
            for (int i = 0; i < ecb.getCount(); i++) {
                int[] blockData = new int[ecb.getDataCodewords()];
                System.arraycopy(dataBytes, offset, blockData, 0, blockData.length);
                offset += blockData.length;
                data[block] = blockData;
                correction[block] = errorCorrection(blockData, ecCodewords);
                longest = Math.max(longest, blockData.length);
                block++;
            }
        }

        int[] out = new int[dataBytes.length + blockCount * ecCodewords];
        int n = 0;
        for (int i = 0; i < longest; i++) {
            for (int[] blockData : data) {
                if (i < blockData.length) {
                    out[n] = blockData[i];
                    n++;
                }
            }
        }
        for (int i = 0; i < ecCodewords; i++) {
            for (int[] blockCorrection : correction) {
                out[n] = blockCorrection[i];
                n++;
            }
        }
        return out;
    }

    /** Returns the error correction codewords of a block. */
    private static int[] errorCorrection(int[] blockData, int ecCodewords) {
        int[] buffer = new int[blockData.length + ecCodewords];
        System.arraycopy(blockData, 0, buffer, 0, blockData.length);
        new ReedSolomonEncoder(GenericGF.QR_CODE_FIELD_256).encode(buffer, ecCodewords);
        int[] out = new int[ecCodewords];
        System.arraycopy(buffer, blockData.length, out, 0, ecCodewords);
        return out;
    }

    /** A position detection pattern followed by the four light modules of its quiet zone. */
    private static final boolean[] LIGHT_AFTER = {
            true, false, true, true, true, false, true, false, false, false, false,
    };

    /** The four light modules of a quiet zone followed by a position detection pattern. */
    private static final boolean[] LIGHT_BEFORE = {
            false, false, false, false, true, false, true, true, true, false, true,
    };

    /** The patterns a symbol is penalised for holding outside its corners. */
    private static final boolean[][] PATTERNS = {LIGHT_AFTER, LIGHT_BEFORE};

    /** A symbol being built: the modules, and which of them belong to a function pattern. */
    private static final class QrMatrix {

        private final int dimension;
        private final boolean[] dark;
        private final boolean[] reserved;

        private QrMatrix(int dimension) {
            this.dimension = dimension;
            this.dark = new boolean[dimension * dimension];
            this.reserved = new boolean[dimension * dimension];
        }

        private void set(int x, int y, boolean value) {
            dark[y * dimension + x] = value;
            reserved[y * dimension + x] = true;
        }

        private boolean get(int x, int y) {
            return dark[y * dimension + x];
        }

        private boolean isReserved(int x, int y) {
            return reserved[y * dimension + x];
        }

        /** Draws the position detection, separator, timing and alignment patterns. */
        private void embedPatterns(int version) {
            embedPositionDetectionPattern(0, 0);
            embedPositionDetectionPattern(dimension - 7, 0);
            embedPositionDetectionPattern(0, dimension - 7);

            // The separators around the position detection patterns.
            for (int i = 0; i < 8; i++) {
                set(i, 7, false);
                set(7, i, false);
                set(dimension - 1 - i, 7, false);
                set(dimension - 8, i, false);
                set(i, dimension - 8, false);
                set(7, dimension - 1 - i, false);
            }

            // The single dark module next to the format information.
            set(8, dimension - 8, true);

            // The alignment patterns, which do not overlap a position detection pattern. They are
            // drawn before the timing patterns, which they share their modules with.
            int[] centers = Version.getVersionForNumber(version).getAlignmentPatternCenters();
            for (int row : centers) {
                for (int column : centers) {
                    if (isReserved(column, row)) {
                        continue;
                    }
                    embedAlignmentPattern(column, row);
                }
            }

            // The timing patterns.
            for (int i = 8; i < dimension - 8; i++) {
                if (!isReserved(i, 6)) {
                    set(i, 6, i % 2 == 0);
                }
                if (!isReserved(6, i)) {
                    set(6, i, i % 2 == 0);
                }
            }

            // The rest of the format information area is reserved before the data is written.
            for (int i = 0; i <= 8; i++) {
                reserved[8 * dimension + i] = true;
                reserved[i * dimension + 8] = true;
            }
            for (int i = 0; i < 8; i++) {
                reserved[8 * dimension + dimension - 1 - i] = true;
                reserved[(dimension - 1 - i) * dimension + 8] = true;
            }
            if (version >= 7) {
                for (int i = 0; i < 6; i++) {
                    for (int j = 0; j < 3; j++) {
                        reserved[i * dimension + dimension - 11 + j] = true;
                        reserved[(dimension - 11 + j) * dimension + i] = true;
                    }
                }
            }
        }

        private void embedPositionDetectionPattern(int left, int top) {
            for (int y = 0; y < 7; y++) {
                for (int x = 0; x < 7; x++) {
                    boolean ring = x == 0 || x == 6 || y == 0 || y == 6;
                    boolean center = x >= 2 && x <= 4 && y >= 2 && y <= 4;
                    set(left + x, top + y, ring || center);
                }
            }
        }

        private void embedAlignmentPattern(int centerX, int centerY) {
            for (int y = -2; y <= 2; y++) {
                for (int x = -2; x <= 2; x++) {
                    boolean light = (Math.abs(x) == 1 && Math.abs(y) <= 1)
                            || (Math.abs(y) == 1 && Math.abs(x) <= 1);
                    set(centerX + x, centerY + y, !light);
                }
            }
        }

        /**
         * The modules of the format information next to the top left position detection pattern,
         * from its least to its most significant bit.
         */
        private static final int[][] FORMAT_INFO_COORDINATES = {
                {8, 0}, {8, 1}, {8, 2}, {8, 3}, {8, 4}, {8, 5}, {8, 7}, {8, 8},
                {7, 8}, {5, 8}, {4, 8}, {3, 8}, {2, 8}, {1, 8}, {0, 8},
        };

        /** Writes the format information of the error correction level and the mask. */
        private void embedFormatInfo(int mask) {
            // The error correction level M is 0 in the five bits of the format information, which
            // leaves the mask, and the ten bits of its BCH code follow.
            int bits = ((mask << 10) | bch(mask << 10, 0x537, 10)) ^ 0x5412;

            for (int i = 0; i < 15; i++) {
                boolean bit = ((bits >> i) & 1) == 1;
                int[] coordinates = FORMAT_INFO_COORDINATES[i];
                setFormat(coordinates[0], coordinates[1], bit);
                if (i < 8) {
                    // The copy next to the top right position detection pattern.
                    setFormat(dimension - 1 - i, 8, bit);
                } else {
                    // The copy next to the bottom left position detection pattern.
                    setFormat(8, dimension - 7 + (i - 8), bit);
                }
            }
        }

        private void setFormat(int x, int y, boolean bit) {
            dark[y * dimension + x] = bit;
            reserved[y * dimension + x] = true;
        }

        /** Writes the version information, which versions seven and up carry. */
        private void embedVersionInfo(int version) {
            if (version < 7) {
                return;
            }
            int bits = (version << 12) | bch(version << 12, 0x1F25, 12);
            for (int i = 0; i < 18; i++) {
                boolean bit = ((bits >> i) & 1) == 1;
                setFormat(dimension - 11 + i % 3, i / 3, bit);
                setFormat(i / 3, dimension - 11 + i % 3, bit);
            }
        }

        /** Returns the remainder of the polynomial division the BCH codes of the standard use. */
        private static int bch(int value, int generator, int degree) {
            int remainder = value;
            while (highestBit(remainder) >= highestBit(generator)) {
                remainder ^= generator << (highestBit(remainder) - highestBit(generator));
            }
            return remainder & ((1 << degree) - 1);
        }

        private static int highestBit(int value) {
            return value == 0 ? -1 : 31 - Integer.numberOfLeadingZeros(value);
        }

        /** Writes the codewords into the free modules of the symbol, with a mask applied. */
        private void embedData(int[] codewords, int mask) {
            int bit = 0;
            int total = codewords.length * 8;
            boolean upwards = true;
            for (int right = dimension - 1; right >= 1; right -= 2) {
                if (right == 6) {
                    // The vertical timing pattern takes a whole column out of the grid.
                    right = 5;
                }
                for (int step = 0; step < dimension; step++) {
                    int y = upwards ? dimension - 1 - step : step;
                    for (int column = right; column > right - 2; column--) {
                        if (isReserved(column, y)) {
                            continue;
                        }
                        boolean value = false;
                        if (bit < total) {
                            value = ((codewords[bit / 8] >> (7 - bit % 8)) & 1) == 1;
                            bit++;
                        }
                        if (maskBit(column, y, mask)) {
                            value = !value;
                        }
                        set(column, y, value);
                    }
                }
                upwards = !upwards;
            }
        }

        /** Reports whether a mask inverts a module, as the mask patterns of the standard do. */
        private static boolean maskBit(int x, int y, int mask) {
            return switch (mask) {
                case 0 -> (y + x) % 2 == 0;
                case 1 -> y % 2 == 0;
                case 2 -> x % 3 == 0;
                case 3 -> (y + x) % 3 == 0;
                case 4 -> (y / 2 + x / 3) % 2 == 0;
                case 5 -> (y * x) % 2 + (y * x) % 3 == 0;
                case 6 -> ((y * x) % 2 + (y * x) % 3) % 2 == 0;
                default -> ((y + x) % 2 + (y * x) % 3) % 2 == 0;
            };
        }

        /** Returns the penalty of the symbol, by the four rules of the standard. */
        private int penalty() {
            return runPenalty() + blockPenalty() + patternPenalty() + balancePenalty();
        }

        /** Penalises runs of five or more modules of one colour in a row or a column. */
        private int runPenalty() {
            int penalty = 0;
            for (int horizontal = 0; horizontal < 2; horizontal++) {
                for (int i = 0; i < dimension; i++) {
                    int run = 0;
                    int previous = -1;
                    for (int j = 0; j < dimension; j++) {
                        int bit = (horizontal == 0 ? get(j, i) : get(i, j)) ? 1 : 0;
                        if (bit == previous) {
                            run++;
                        } else {
                            if (run >= 5) {
                                penalty += PENALTY_RUN + (run - 5);
                            }
                            run = 1;
                            previous = bit;
                        }
                    }
                    if (run >= 5) {
                        penalty += PENALTY_RUN + (run - 5);
                    }
                }
            }
            return penalty;
        }

        /** Penalises blocks of two by two modules of one colour. */
        private int blockPenalty() {
            int penalty = 0;
            for (int y = 0; y < dimension - 1; y++) {
                for (int x = 0; x < dimension - 1; x++) {
                    boolean value = get(x, y);
                    if (value == get(x + 1, y) && value == get(x, y + 1)
                            && value == get(x + 1, y + 1)) {
                        penalty += PENALTY_BLOCK;
                    }
                }
            }
            return penalty;
        }

        /**
         * Penalises patterns that a reader could mistake for a position detection pattern: every
         * eleven modules of the symbol that hold the 1:1:3:1:1 ratio of such a pattern next to
         * four light modules, whichever side they are on.
         */
        private int patternPenalty() {
            int patterns = 0;
            for (int start = 0; start <= dimension - 11; start++) {
                for (int line = 0; line < dimension; line++) {
                    for (boolean[] pattern : PATTERNS) {
                        if (matches(start, line, pattern, true)) {
                            patterns++;
                        }
                        if (matches(start, line, pattern, false)) {
                            patterns++;
                        }
                    }
                }
            }
            return patterns * PENALTY_PATTERN;
        }

        /** Reports whether the modules of a line from a starting point are the given pattern. */
        private boolean matches(int start, int line, boolean[] pattern, boolean horizontal) {
            for (int i = 0; i < pattern.length; i++) {
                boolean module = horizontal ? get(start + i, line) : get(line, start + i);
                if (module != pattern[i]) {
                    return false;
                }
            }
            return true;
        }

        /** Penalises a symbol whose dark modules are not about half of it. */
        private int balancePenalty() {
            int darkModules = 0;
            for (boolean module : dark) {
                if (module) {
                    darkModules++;
                }
            }
            int total = dimension * dimension;
            return Math.abs(darkModules * 2 - total) * 10 / total * PENALTY_BALANCE;
        }

        private QrCode toQrCode() {
            boolean[] modules = new boolean[dark.length];
            System.arraycopy(dark, 0, modules, 0, dark.length);
            return new QrCode(modules, dimension);
        }
    }
}
