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

import com.google.zxing.common.reedsolomon.GenericGF;
import com.google.zxing.common.reedsolomon.ReedSolomonEncoder;
import com.google.zxing.qrcode.decoder.ErrorCorrectionLevel;
import com.google.zxing.qrcode.decoder.Version;
import java.util.ArrayList;
import java.util.List;

/**
 * The QR code encoder of the Go {@code github.com/boombuler/barcode/qr} package.
 *
 * <p>The content is encoded with the error correction level M, in the first of the numeric, the
 * alphanumeric and the byte mode it fits into, which is what the Go library asks for with
 * {@code qr.M} and {@code qr.Auto}. Of the eight mask patterns the one with the lowest penalty
 * wins.
 */
final class QrSymbol {

    /** The characters of the alphanumeric mode, in the order of their values. */
    private static final String ALPHANUMERIC = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:";

    private static final ErrorCorrectionLevel LEVEL = ErrorCorrectionLevel.M;

    private static final int PAD_FIRST = 0xEC;

    private static final int PAD_SECOND = 0x11;

    private static final int MASK_COUNT = 8;

    private QrSymbol() {
    }

    /** The way the characters of the content are turned into bits. */
    private enum Mode {
        NUMERIC(1),
        ALPHANUMERIC(2),
        BYTE(4);

        private final int indicator;

        Mode(int indicator) {
            this.indicator = indicator;
        }

        /** Returns the number of bits the character count of this mode takes in a version. */
        int charCountBits(int version) {
            if (version < 10) {
                return this == NUMERIC ? 10 : this == ALPHANUMERIC ? 9 : 8;
            }
            if (version < 27) {
                return this == NUMERIC ? 12 : this == ALPHANUMERIC ? 11 : 16;
            }
            return this == NUMERIC ? 14 : this == ALPHANUMERIC ? 13 : 16;
        }
    }

    /**
     * Encodes content into the modules of a QR code.
     *
     * @param content the bytes to encode
     * @return the modules of the symbol, indexed by row and then by column, or {@code null} when
     *     the content is too long for a QR code
     */
    static boolean[][] encode(byte[] content) {
        Payload payload = payload(content);
        if (payload == null) {
            return null;
        }
        return render(payload.codewords(), payload.version());
    }

    /** The codewords of the content and the version of the symbol that holds them. */
    private record Payload(int[] codewords, int version) {
    }

    /**
     * Encodes content into the codewords of a symbol.
     *
     * @return the codewords and the version, or {@code null} when the content is too long
     */
    private static Payload payload(byte[] content) {
        Mode mode = Mode.NUMERIC;
        int version = 0;
        if (isNumeric(content)) {
            version = smallestVersion(mode, numericBits(content.length));
        }
        if (version == 0 && isAlphanumeric(content)) {
            mode = Mode.ALPHANUMERIC;
            version = smallestVersion(mode, alphanumericBits(content.length));
        }
        if (version == 0) {
            mode = Mode.BYTE;
            version = smallestVersion(mode, content.length * 8);
        }
        if (version == 0) {
            return null;
        }

        BitSink bits = new BitSink();
        bits.add(mode.indicator, 4);
        bits.add(content.length, mode.charCountBits(version));
        appendPayload(bits, content, mode);
        addPaddingAndTerminator(bits, dataCodewords(version) * 8);
        return new Payload(interleave(bits.bytes(), version), version);
    }

    private static void appendPayload(BitSink bits, byte[] content, Mode mode) {
        switch (mode) {
            case NUMERIC:
                for (int i = 0; i < content.length; i += 3) {
                    int group = Math.min(3, content.length - i);
                    int value = 0;
                    for (int k = 0; k < group; k++) {
                        value = value * 10 + (content[i + k] - '0');
                    }
                    bits.add(value, group == 3 ? 10 : group == 2 ? 7 : 4);
                }
                break;
            case ALPHANUMERIC:
                for (int i = 0; i < content.length; i += 2) {
                    int first = ALPHANUMERIC.indexOf((char) (content[i] & 0xFF));
                    if (i + 1 < content.length) {
                        int second = ALPHANUMERIC.indexOf((char) (content[i + 1] & 0xFF));
                        bits.add(first * 45 + second, 11);
                    } else {
                        bits.add(first, 6);
                    }
                }
                break;
            default:
                for (byte b : content) {
                    bits.add(b & 0xFF, 8);
                }
                break;
        }
    }

    /** Terminates the bit stream and fills the rest of the data codewords with the padding bytes. */
    private static void addPaddingAndTerminator(BitSink bits, int capacityBits) {
        for (int i = 0; i < 4 && bits.size() < capacityBits; i++) {
            bits.add(0, 1);
        }
        while (bits.size() % 8 != 0) {
            bits.add(0, 1);
        }
        for (int i = 0; bits.size() < capacityBits; i++) {
            bits.add(i % 2 == 0 ? PAD_FIRST : PAD_SECOND, 8);
        }
    }

    /**
     * Returns the smallest version whose data codewords hold the header and the given number of
     * payload bits, or zero when even the largest version is too small.
     */
    private static int smallestVersion(Mode mode, int payloadBits) {
        for (int version = 1; version <= 40; version++) {
            if (dataCodewords(version) * 8 >= 4 + mode.charCountBits(version) + payloadBits) {
                return version;
            }
        }
        return 0;
    }

    private static int numericBits(int length) {
        int bits = length / 3 * 10;
        switch (length % 3) {
            case 1:
                return bits + 4;
            case 2:
                return bits + 7;
            default:
                return bits;
        }
    }

    private static int alphanumericBits(int length) {
        return length / 2 * 11 + length % 2 * 6;
    }

    private static boolean isNumeric(byte[] content) {
        for (byte b : content) {
            if (b < '0' || b > '9') {
                return false;
            }
        }
        return true;
    }

    private static boolean isAlphanumeric(byte[] content) {
        for (byte b : content) {
            if (ALPHANUMERIC.indexOf((char) (b & 0xFF)) < 0) {
                return false;
            }
        }
        return true;
    }

    private static int dataCodewords(int version) {
        Version.ECBlocks blocks = Version.getVersionForNumber(version).getECBlocksForLevel(LEVEL);
        int total = 0;
        for (Version.ECB block : blocks.getECBlocks()) {
            total += block.getCount() * block.getDataCodewords();
        }
        return total;
    }

    /**
     * Splits the data codewords into the blocks of the version, adds the error correction
     * codewords of each block and interleaves them, as the QR code standard prescribes.
     */
    private static int[] interleave(int[] data, int version) {
        Version.ECBlocks blocks = Version.getVersionForNumber(version).getECBlocksForLevel(LEVEL);
        int ecCodewords = blocks.getECCodewordsPerBlock();
        ReedSolomonEncoder encoder = new ReedSolomonEncoder(GenericGF.QR_CODE_FIELD_256);

        List<int[]> dataBlocks = new ArrayList<>();
        List<int[]> ecBlocks = new ArrayList<>();
        int offset = 0;
        int longestBlock = 0;
        for (Version.ECB block : blocks.getECBlocks()) {
            for (int i = 0; i < block.getCount(); i++) {
                int length = block.getDataCodewords();
                int[] dataBlock = new int[length];
                System.arraycopy(data, offset, dataBlock, 0, length);
                offset += length;
                longestBlock = Math.max(longestBlock, length);

                int[] withEc = new int[length + ecCodewords];
                System.arraycopy(dataBlock, 0, withEc, 0, length);
                encoder.encode(withEc, ecCodewords);
                int[] ecBlock = new int[ecCodewords];
                System.arraycopy(withEc, length, ecBlock, 0, ecCodewords);

                dataBlocks.add(dataBlock);
                ecBlocks.add(ecBlock);
            }
        }

        int[] out = new int[Version.getVersionForNumber(version).getTotalCodewords()];
        int n = 0;
        for (int i = 0; i < longestBlock; i++) {
            for (int[] block : dataBlocks) {
                if (i < block.length) {
                    out[n++] = block[i];
                }
            }
        }
        for (int i = 0; i < ecCodewords; i++) {
            for (int[] block : ecBlocks) {
                out[n++] = block[i];
            }
        }
        return out;
    }

    /** Draws the symbol with every mask pattern and returns the one with the lowest penalty. */
    private static boolean[][] render(int[] codewords, int version) {
        boolean[][] best = null;
        int lowestPenalty = Integer.MAX_VALUE;
        for (int mask = 0; mask < MASK_COUNT; mask++) {
            boolean[][] candidate = draw(codewords, version, mask);
            int penalty = penalty(candidate);
            if (penalty < lowestPenalty) {
                lowestPenalty = penalty;
                best = candidate;
            }
        }
        return best;
    }

    private static boolean[][] draw(int[] codewords, int version, int mask) {
        int dimension = Version.getVersionForNumber(version).getDimensionForVersion();
        boolean[][] modules = new boolean[dimension][dimension];
        boolean[][] function = new boolean[dimension][dimension];

        drawFinderPatterns(modules, function, dimension);
        drawAlignmentPatterns(modules, function, version);
        drawTimingPatterns(modules, function, dimension);
        drawVersionInfo(modules, function, version, dimension);
        drawFormatInfo(modules, function, mask, dimension);
        drawData(modules, function, codewords, mask, dimension);
        return modules;
    }

    private static void drawFinderPatterns(boolean[][] modules, boolean[][] function, int dimension) {
        int[][] corners = {{0, 0}, {dimension - 7, 0}, {0, dimension - 7}};
        for (int[] corner : corners) {
            for (int dy = -1; dy <= 7; dy++) {
                for (int dx = -1; dx <= 7; dx++) {
                    int x = corner[0] + dx;
                    int y = corner[1] + dy;
                    if (x < 0 || x >= dimension || y < 0 || y >= dimension) {
                        continue;
                    }
                    boolean dark = dx >= 0 && dx <= 6 && dy >= 0 && dy <= 6
                            && (dx == 0 || dx == 6 || dy == 0 || dy == 6
                            || (dx >= 2 && dx <= 4 && dy >= 2 && dy <= 4));
                    modules[y][x] = dark;
                    function[y][x] = true;
                }
            }
        }
        // The dark module next to the lower left finder pattern.
        modules[dimension - 8][8] = true;
        function[dimension - 8][8] = true;
    }

    private static void drawTimingPatterns(boolean[][] modules, boolean[][] function, int dimension) {
        for (int i = 8; i < dimension - 8; i++) {
            boolean dark = i % 2 == 0;
            modules[6][i] = dark;
            function[6][i] = true;
            modules[i][6] = dark;
            function[i][6] = true;
        }
    }

    /**
     * Draws the alignment patterns of the version. The three that would sit on a finder pattern
     * are left out, which is why this runs before the timing patterns are drawn: only the corners
     * are taken yet.
     */
    private static void drawAlignmentPatterns(boolean[][] modules, boolean[][] function, int version) {
        int[] centers = Version.getVersionForNumber(version).getAlignmentPatternCenters();
        for (int cy : centers) {
            for (int cx : centers) {
                if (function[cy][cx]) {
                    continue;
                }
                for (int dy = -2; dy <= 2; dy++) {
                    for (int dx = -2; dx <= 2; dx++) {
                        modules[cy + dy][cx + dx] =
                                Math.max(Math.abs(dx), Math.abs(dy)) != 1;
                        function[cy + dy][cx + dx] = true;
                    }
                }
            }
        }
    }

    private static void drawVersionInfo(
            boolean[][] modules, boolean[][] function, int version, int dimension) {
        if (version < 7) {
            return;
        }
        int bits = versionInfoBits(version);
        int bitIndex = 0;
        for (int i = 0; i < 6; i++) {
            for (int j = 0; j < 3; j++) {
                boolean bit = ((bits >> bitIndex) & 1) == 1;
                bitIndex++;
                modules[dimension - 11 + j][i] = bit;
                function[dimension - 11 + j][i] = true;
                modules[i][dimension - 11 + j] = bit;
                function[i][dimension - 11 + j] = true;
            }
        }
    }

    private static void drawFormatInfo(
            boolean[][] modules, boolean[][] function, int mask, int dimension) {
        int bits = formatInfoBits(mask);
        int[][] coordinates = {
            {8, 0}, {8, 1}, {8, 2}, {8, 3}, {8, 4}, {8, 5}, {8, 7}, {8, 8},
            {7, 8}, {5, 8}, {4, 8}, {3, 8}, {2, 8}, {1, 8}, {0, 8},
        };
        for (int i = 0; i < 15; i++) {
            boolean bit = ((bits >> i) & 1) == 1;
            int x1 = coordinates[i][0];
            int y1 = coordinates[i][1];
            modules[y1][x1] = bit;
            function[y1][x1] = true;

            int x2;
            int y2;
            if (i < 8) {
                x2 = dimension - i - 1;
                y2 = 8;
            } else {
                x2 = 8;
                y2 = dimension - 7 + (i - 8);
            }
            modules[y2][x2] = bit;
            function[y2][x2] = true;
        }
    }

    private static void drawData(
            boolean[][] modules, boolean[][] function, int[] codewords, int mask, int dimension) {
        int bitIndex = 0;
        int totalBits = codewords.length * 8;
        int direction = -1;
        int y = dimension - 1;
        int x = dimension - 1;
        while (x > 0) {
            if (x == 6) {
                x--;
            }
            while (y >= 0 && y < dimension) {
                for (int i = 0; i < 2; i++) {
                    int column = x - i;
                    if (function[y][column]) {
                        continue;
                    }
                    boolean bit = false;
                    if (bitIndex < totalBits) {
                        bit = ((codewords[bitIndex / 8] >> (7 - bitIndex % 8)) & 1) == 1;
                        bitIndex++;
                    }
                    modules[y][column] = bit ^ masked(mask, y, column);
                }
                y += direction;
            }
            direction = -direction;
            y += direction;
            x -= 2;
        }
    }

    /** Reports whether the mask pattern inverts the module in the given row and column. */
    private static boolean masked(int mask, int row, int column) {
        switch (mask) {
            case 0:
                return (row + column) % 2 == 0;
            case 1:
                return row % 2 == 0;
            case 2:
                return column % 3 == 0;
            case 3:
                return (row + column) % 3 == 0;
            case 4:
                return (row / 2 + column / 3) % 2 == 0;
            case 5:
                return row * column % 2 + row * column % 3 == 0;
            case 6:
                return (row * column % 2 + row * column % 3) % 2 == 0;
            default:
                return ((row + column) % 2 + row * column % 3) % 2 == 0;
        }
    }

    /** Returns the fifteen bits of the format information, least significant bit first. */
    private static int formatInfoBits(int mask) {
        int data = (formatLevelBits() << 3) | mask;
        int bits = data << 10;
        for (int i = 4; i >= 0; i--) {
            if ((bits & (1 << (i + 10))) != 0) {
                bits ^= 0x537 << i;
            }
        }
        return ((data << 10) | bits) ^ 0x5412;
    }

    private static int formatLevelBits() {
        return LEVEL.getBits();
    }

    /** Returns the eighteen bits of the version information of versions seven and above. */
    private static int versionInfoBits(int version) {
        int bits = version << 12;
        for (int i = 5; i >= 0; i--) {
            if ((bits & (1 << (i + 12))) != 0) {
                bits ^= 0x1F25 << i;
            }
        }
        return (version << 12) | bits;
    }

    /** Returns the penalty of a symbol: the sum of the four scores of the QR code standard. */
    private static int penalty(boolean[][] modules) {
        return penaltyRule1(modules)
                + penaltyRule2(modules)
                + penaltyRule3(modules)
                + penaltyRule4(modules);
    }

    /** Penalises runs of five or more modules of the same colour in a row or a column. */
    private static int penaltyRule1(boolean[][] modules) {
        int dimension = modules.length;
        int result = 0;
        for (int i = 0; i < dimension; i++) {
            int rowRun = 1;
            int columnRun = 1;
            for (int j = 1; j < dimension; j++) {
                if (modules[i][j] == modules[i][j - 1]) {
                    rowRun++;
                } else {
                    result += score(rowRun);
                    rowRun = 1;
                }
                if (modules[j][i] == modules[j - 1][i]) {
                    columnRun++;
                } else {
                    result += score(columnRun);
                    columnRun = 1;
                }
            }
            result += score(rowRun);
            result += score(columnRun);
        }
        return result;
    }

    private static int score(int run) {
        return run >= 5 ? run - 5 + 3 : 0;
    }

    /** Penalises blocks of two by two modules of the same colour. */
    private static int penaltyRule2(boolean[][] modules) {
        int dimension = modules.length;
        int result = 0;
        for (int y = 0; y < dimension - 1; y++) {
            for (int x = 0; x < dimension - 1; x++) {
                boolean first = modules[y][x];
                if (modules[y][x + 1] == first
                        && modules[y + 1][x] == first
                        && modules[y + 1][x + 1] == first) {
                    result += 3;
                }
            }
        }
        return result;
    }

    /** Penalises patterns that look like the finder pattern, in rows and in columns. */
    private static int penaltyRule3(boolean[][] modules) {
        boolean[] pattern1 = {true, false, true, true, true, false, true, false, false, false, false};
        boolean[] pattern2 = {false, false, false, false, true, false, true, true, true, false, true};
        int dimension = modules.length;
        int result = 0;
        for (int start = 0; start <= dimension - pattern1.length; start++) {
            for (int line = 0; line < dimension; line++) {
                boolean rowFirst = true;
                boolean rowSecond = true;
                boolean columnFirst = true;
                boolean columnSecond = true;
                for (int i = 0; i < pattern1.length; i++) {
                    boolean inRow = modules[line][start + i];
                    rowFirst &= inRow == pattern1[i];
                    rowSecond &= inRow == pattern2[i];
                    boolean inColumn = modules[start + i][line];
                    columnFirst &= inColumn == pattern1[i];
                    columnSecond &= inColumn == pattern2[i];
                }
                if (rowFirst || rowSecond) {
                    result += 40;
                }
                if (columnFirst || columnSecond) {
                    result += 40;
                }
            }
        }
        return result;
    }

    /** Penalises a symbol whose share of dark modules is far from one half. */
    private static int penaltyRule4(boolean[][] modules) {
        int dimension = modules.length;
        int dark = 0;
        for (boolean[] row : modules) {
            for (boolean module : row) {
                if (module) {
                    dark++;
                }
            }
        }
        int total = dimension * dimension;
        return Math.abs(dark * 2 - total) * 10 / total * 10;
    }

    /** A stream of bits, written most significant bit first, as Go's {@code utils.BitList}. */
    private static final class BitSink {

        private final List<Boolean> bits = new ArrayList<>();

        void add(int value, int count) {
            for (int i = count - 1; i >= 0; i--) {
                bits.add(((value >> i) & 1) == 1);
            }
        }

        int size() {
            return bits.size();
        }

        int[] bytes() {
            int[] out = new int[bits.size() / 8];
            for (int i = 0; i < out.length; i++) {
                int value = 0;
                for (int k = 0; k < 8; k++) {
                    value = (value << 1) | (bits.get(i * 8 + k) ? 1 : 0);
                }
                out[i] = value;
            }
            return out;
        }
    }
}
