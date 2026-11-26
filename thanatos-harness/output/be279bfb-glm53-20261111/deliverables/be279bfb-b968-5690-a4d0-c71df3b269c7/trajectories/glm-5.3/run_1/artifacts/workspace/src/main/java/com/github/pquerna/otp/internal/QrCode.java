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

import java.nio.charset.StandardCharsets;

/**
 * A QR code symbol, as the Go {@code boombuler/barcode} module writes one:
 * error correction level M, the mask with the lowest ISO penalty, and a version
 * number encoded in binary rather than decimal.
 */
public final class QrCode {

    private final boolean[][] modules;

    private QrCode(boolean[][] modules) {
        this.modules = modules;
    }

    /**
     * Returns the number of modules on a side.
     *
     * @return the size of the symbol
     */
    public int size() {
        return this.modules.length;
    }

    /**
     * Returns whether a module is dark.
     *
     * @param x the column of the module
     * @param y the row of the module
     * @return whether the module is dark
     */
    public boolean dark(int x, int y) {
        return this.modules[y][x];
    }

    /**
     * Encodes content as a QR code, or reports that no encoding fits it.
     *
     * @param content the content to encode, as UTF-8
     * @return the QR code
     * @throws OtpException when the content fits no version, with Go's error
     *         text
     */
    public static QrCode encode(String content) throws OtpException {
        byte[] data = content.getBytes(StandardCharsets.UTF_8);
        int mode = pickMode(content, data);
        int version = pickVersion(data, content.length(), mode);
        if (version < 0) {
            throw new OtpException("No encoding found to encode \"" + content + "\"");
        }
        int[][] matrix = null;
        int bestPenalty = 0;
        int size = 17 + 4 * version;
        for (int mask = 0; mask < 8; mask++) {
            int[][] candidate = buildMatrix(version, mask, codewords(data, content, version, mode));
            int penalty = penalty(candidate, size);
            if (matrix == null || penalty < bestPenalty) {
                matrix = candidate;
                bestPenalty = penalty;
            }
        }
        boolean[][] modules = new boolean[size][size];
        for (int y = 0; y < size; y++) {
            for (int x = 0; x < size; x++) {
                modules[y][x] = matrix[y][x] != 0;
            }
        }
        return new QrCode(modules);
    }

    /**
     * Returns the mode with the fewest bits: numeric for digits, alphanumeric
     * for its alphabet, byte for everything else.
     */
    private static int pickMode(String content, byte[] data) {
        boolean numeric = true;
        boolean alphanumeric = true;
        for (int i = 0; i < content.length(); i++) {
            char c = content.charAt(i);
            if (c < '0' || c > '9') {
                numeric = false;
            }
            if (QrTables.ALPHANUMERIC.indexOf(c) < 0) {
                alphanumeric = false;
            }
        }
        if (numeric) {
            return 1;
        }
        if (alphanumeric) {
            return 2;
        }
        return 4;
    }

    /**
     * Returns the smallest version that holds the content, or -1 when none
     * does.
     */
    private static int pickVersion(byte[] data, int length, int mode) {
        for (int version = 1; version <= 40; version++) {
            int capacity = QrTables.dataCodewords(version) * 8;
            long needed = 4 + QrTables.countBits(version, mode);
            switch (mode) {
                case 1:
                    needed += (length / 3) * 10 + (length % 3 == 2 ? 7 : length % 3 == 1 ? 4 : 0);
                    break;
                case 2:
                    needed += (length / 2) * 11 + (length % 2 == 1 ? 6 : 0);
                    break;
                default:
                    needed += (long) data.length * 8;
                    break;
            }
            if (needed <= capacity) {
                return version;
            }
        }
        return -1;
    }

    /**
     * Builds the bit stream of a mode indicator, the content, the terminator
     * and the padding codewords.
     */
    private static boolean[] dataBits(byte[] data, String content, int version, int mode) {
        boolean[] bits = new boolean[QrTables.dataCodewords(version) * 8];
        int n = 0;
        n = addBits(bits, n, mode, 4);
        n = addBits(bits, n, mode == 4 ? data.length : content.length(),
                QrTables.countBits(version, mode));
        if (mode == 1) {
            for (int i = 0; i < content.length(); i += 3) {
                int digits = Math.min(3, content.length() - i);
                long value = Long.parseLong(content.substring(i, i + digits));
                n = addBits(bits, n, value, digits == 3 ? 10 : digits == 2 ? 7 : 4);
            }
        } else if (mode == 2) {
            for (int i = 0; i < content.length(); i += 2) {
                if (i + 1 < content.length()) {
                    long value = (long) QrTables.ALPHANUMERIC.indexOf(content.charAt(i)) * 45
                            + QrTables.ALPHANUMERIC.indexOf(content.charAt(i + 1));
                    n = addBits(bits, n, value, 11);
                } else {
                    n = addBits(bits, n, QrTables.ALPHANUMERIC.indexOf(content.charAt(i)), 6);
                }
            }
        } else {
            for (byte b : data) {
                n = addBits(bits, n, b & 0xff, 8);
            }
        }
        // A terminator of up to four zeroes, then zeroes to a codeword
        // boundary, then the alternating padding codewords.
        n = addBits(bits, n, 0, Math.min(4, bits.length - n));
        while (n % 8 != 0) {
            bits[n] = false;
            n++;
        }
        int pad = 0;
        while (n < bits.length) {
            n = addBits(bits, n, pad % 2 == 0 ? 0xEC : 0x11, 8);
            pad++;
        }
        return bits;
    }

    /**
     * Writes the low {@code n} bits of a value into the stream.
     */
    private static int addBits(boolean[] bits, int n, long value, int count) {
        for (int i = count - 1; i >= 0; i--) {
            bits[n++] = (value & (1L << i)) != 0;
        }
        return n;
    }

    /**
     * Builds the codewords of the final message: the data codewords of every
     * block, interleaved with the error correction codewords of every block.
     */
    private static boolean[] codewords(byte[] data, String content, int version, int mode) {
        boolean[] bits = dataBits(data, content, version, mode);
        int[] bytes = new int[bits.length / 8];
        for (int i = 0; i < bytes.length; i++) {
            int value = 0;
            for (int j = 0; j < 8; j++) {
                value = value << 1 | (bits[i * 8 + j] ? 1 : 0);
            }
            bytes[i] = value;
        }
        int ecPerBlock = QrTables.EC_M[version - 1][0][0];
        int[][] blocks = new int[totalBlocks(version)][];
        int dataOffset = 0;
        int block = 0;
        for (int g = 1; g < QrTables.EC_M[version - 1].length; g++) {
            for (int b = 0; b < QrTables.EC_M[version - 1][g][0]; b++) {
                int size = QrTables.EC_M[version - 1][g][1];
                blocks[block] = new int[size];
                System.arraycopy(bytes, dataOffset, blocks[block], 0, size);
                dataOffset += size;
                block++;
            }
        }
        int[] out = new int[bytes.length + blocks.length * ecPerBlock];
        int n = 0;
        int maxData = 0;
        for (int[] b : blocks) {
            maxData = Math.max(maxData, b.length);
        }
        for (int i = 0; i < maxData; i++) {
            for (int[] b : blocks) {
                if (i < b.length) {
                    out[n++] = b[i];
                }
            }
        }
        int[][] ec = new int[blocks.length][];
        for (int i = 0; i < blocks.length; i++) {
            ec[i] = reedSolomon(blocks[i], ecPerBlock);
        }
        for (int i = 0; i < ecPerBlock; i++) {
            for (int[] anEc : ec) {
                out[n++] = anEc[i];
            }
        }
        boolean[] result = new boolean[out.length * 8];
        for (int i = 0; i < out.length; i++) {
            int value = out[i];
            for (int j = 7; j >= 0; j--) {
                result[i * 8 + (7 - j)] = (value & (1 << j)) != 0;
            }
        }
        return result;
    }

    /**
     * Returns the number of blocks a version splits its data into.
     */
    private static int totalBlocks(int version) {
        int n = 0;
        for (int g = 1; g < QrTables.EC_M[version - 1].length; g++) {
            n += QrTables.EC_M[version - 1][g][0];
        }
        return n;
    }

    /**
     * Returns the error correction codewords of a block.
     */
    private static int[] reedSolomon(int[] data, int ecCount) {
        int[] generator = generatorPolynomial(ecCount);
        int[] out = new int[data.length + ecCount];
        System.arraycopy(data, 0, out, 0, data.length);
        for (int i = 0; i < data.length; i++) {
            int coefficient = out[i];
            if (coefficient != 0) {
                for (int j = 1; j < generator.length; j++) {
                    out[i + j] ^= galoisMultiply(generator[j], coefficient);
                }
            }
        }
        int[] ec = new int[ecCount];
        System.arraycopy(out, data.length, ec, 0, ecCount);
        return ec;
    }

    /**
     * Returns the generator polynomial of the given degree, with its leading
     * coefficient removed.
     */
    private static int[] generatorPolynomial(int degree) {
        int[] poly = new int[degree + 1];
        poly[0] = 1;
        for (int i = 0; i < degree; i++) {
            int a = EXP[i];
            for (int k = poly.length - 1; k > 0; k--) {
                poly[k] = poly[k - 1] ^ galoisMultiply(a, poly[k]);
            }
            poly[0] = galoisMultiply(a, poly[0]);
        }
        // The polynomial is built backwards: reverse it.
        int[] result = new int[degree + 1];
        for (int i = 0; i <= degree; i++) {
            result[i] = poly[degree - i];
        }
        return result;
    }

    private static final int[] EXP = new int[512];
    private static final int[] LOG = new int[256];

    static {
        int x = 1;
        for (int i = 0; i < 255; i++) {
            EXP[i] = x;
            LOG[x] = i;
            x <<= 1;
            if ((x & 0x100) != 0) {
                x ^= 0x11d;
            }
        }
        for (int i = 255; i < 512; i++) {
            EXP[i] = EXP[i - 255];
        }
    }

    /**
     * Multiplies two values in the field QR codes use.
     */
    private static int galoisMultiply(int a, int b) {
        if (a == 0 || b == 0) {
            return 0;
        }
        return EXP[LOG[a] + LOG[b]];
    }

    /**
     * Builds the complete symbol for one mask: the function patterns, the
     * format and version information, and the masked data.
     */
    private static int[][] buildMatrix(int version, int mask, boolean[] dataBits) {
        int size = 17 + 4 * version;
        int[][] m = new int[size][size];
        for (int[] row : m) {
            java.util.Arrays.fill(row, -1);
        }
        // Finder patterns with separators.
        int[][] origins = {{0, 0}, {size - 7, 0}, {0, size - 7}};
        for (int[] origin : origins) {
            for (int i = -1; i < 8; i++) {
                for (int j = -1; j < 8; j++) {
                    int x = origin[0] + i;
                    int y = origin[1] + j;
                    if (x < 0 || x >= size || y < 0 || y >= size) {
                        continue;
                    }
                    int v;
                    if (i == -1 || i == 7 || j == -1 || j == 7) {
                        v = 0;
                    } else if (i == 0 || i == 6 || j == 0 || j == 6
                            || (i >= 2 && i <= 4 && j >= 2 && j <= 4)) {
                        v = 1;
                    } else {
                        v = 0;
                    }
                    m[y][x] = v;
                }
            }
        }
        // Timing patterns.
        for (int i = 8; i < size - 8; i++) {
            m[6][i] = i % 2 == 0 ? 1 : 0;
            m[i][6] = i % 2 == 0 ? 1 : 0;
        }
        // Alignment patterns.
        int[] align = QrTables.ALIGN[version - 1];
        for (int cx : align) {
            for (int cy : align) {
                if ((cx == 6 && cy == 6) || (cx == 6 && cy == size - 7)
                        || (cx == size - 7 && cy == 6)) {
                    continue;
                }
                for (int i = -2; i <= 2; i++) {
                    for (int j = -2; j <= 2; j++) {
                        m[cy + j][cx + i] = (i == -2 || i == 2 || j == -2 || j == 2
                                || (i == 0 && j == 0)) ? 1 : 0;
                    }
                }
            }
        }
        // The dark module.
        m[size - 8][8] = 1;
        // Format information.
        int formatInfo = formatBits(mask);
        for (int i = 0; i < 6; i++) {
            m[i][8] = bit(formatInfo, i);
        }
        m[7][8] = bit(formatInfo, 6);
        m[8][8] = bit(formatInfo, 7);
        m[8][7] = bit(formatInfo, 8);
        for (int i = 0; i < 6; i++) {
            m[8][5 - i] = bit(formatInfo, 9 + i);
        }
        for (int i = 0; i < 7; i++) {
            m[size - 1 - i][8] = bit(formatInfo, 14 - i);
        }
        for (int i = 0; i < 8; i++) {
            m[8][size - 8 + i] = bit(formatInfo, 7 - i);
        }
        // Version information, in binary as boombuler writes it.
        if (version >= 7) {
            int vi = versionInfoBits(version);
            for (int i = 0; i < 18; i++) {
                m[size - 11 + (i % 3)][i / 3] = bit(vi, i);
                m[i / 3][size - 11 + (i % 3)] = bit(vi, i);
            }
        }
        // The data, in pairs of columns, from the right, alternating upwards.
        // The modules no function pattern used take the data; QR versions leave
        // a few of them unused after the codewords.
        int index = 0;
        int total = 0;
        for (int y = 0; y < size; y++) {
            for (int x = 0; x < size; x++) {
                if (m[y][x] < 0) {
                    total++;
                }
            }
        }
        int col = size - 1;
        boolean up = true;
        while (col > 0) {
            if (col == 6) {
                col--;
            }
            for (int step = 0; step < size; step++) {
                int row = up ? size - 1 - step : step;
                for (int c = col; c >= col - 1; c--) {
                    if (m[row][c] < 0) {
                        boolean value = index < dataBits.length ? dataBits[index] : false;
                        index++;
                        if (maskBit(mask, c, row)) {
                            value = !value;
                        }
                        m[row][c] = value ? 1 : 0;
                    }
                }
            }
            up = !up;
            col -= 2;
        }
        if (index > total) {
            throw new IllegalStateException("QR data placement mismatch");
        }
        return m;
    }

    private static int bit(int value, int index) {
        return (value >> index) & 1;
    }

    /**
     * Returns the format information of level M and a mask.
     */
    private static int formatBits(int mask) {
        int data = mask;
        int remainder = data << 10;
        for (int i = 14; i >= 10; i--) {
            if ((remainder >> i & 1) != 0) {
                remainder ^= 0x537 << (i - 10);
            }
        }
        return ((data << 10) | remainder) ^ 0x5412;
    }

    /**
     * Returns the version information of a version, which boombuler computes
     * from the binary version number.
     */
    private static int versionInfoBits(int version) {
        int remainder = version << 12;
        for (int i = 24; i >= 12; i--) {
            if ((remainder >> i & 1) != 0) {
                remainder ^= 0x1f25 << (i - 12);
            }
        }
        return (version << 12) | remainder;
    }

    /**
     * Returns whether a mask turns a module dark.
     */
    private static boolean maskBit(int mask, int x, int y) {
        switch (mask) {
            case 0:
                return (x + y) % 2 == 0;
            case 1:
                return y % 2 == 0;
            case 2:
                return x % 3 == 0;
            case 3:
                return (x + y) % 3 == 0;
            case 4:
                return (y / 2 + x / 3) % 2 == 0;
            case 5:
                return (x * y) % 2 + (x * y) % 3 == 0;
            case 6:
                return ((x * y) % 2 + (x * y) % 3) % 2 == 0;
            default:
                return ((x + y) % 2 + (x * y) % 3) % 2 == 0;
        }
    }

    /**
     * Returns the ISO 18004 penalty of a complete symbol.
     */
    private static int penalty(int[][] m, int size) {
        int total = 0;
        int[] line = new int[size];
        for (int y = 0; y < size; y++) {
            for (int x = 0; x < size; x++) {
                line[x] = m[y][x];
            }
            total += runPenalty(line);
        }
        for (int x = 0; x < size; x++) {
            for (int y = 0; y < size; y++) {
                line[y] = m[y][x];
            }
            total += runPenalty(line);
        }
        for (int y = 0; y < size - 1; y++) {
            for (int x = 0; x < size - 1; x++) {
                int v = m[y][x];
                if (m[y][x + 1] == v && m[y + 1][x] == v && m[y + 1][x + 1] == v) {
                    total += 3;
                }
            }
        }
        int[] pattern1 = {1, 0, 1, 1, 1, 0, 1, 0, 0, 0, 0};
        int[] pattern2 = {0, 0, 0, 0, 1, 0, 1, 1, 1, 0, 1};
        for (int y = 0; y < size; y++) {
            System.arraycopy(m[y], 0, line, 0, size);
            total += finderPenalty(line, pattern1) + finderPenalty(line, pattern2);
        }
        for (int x = 0; x < size; x++) {
            for (int y = 0; y < size; y++) {
                line[y] = m[y][x];
            }
            total += finderPenalty(line, pattern1) + finderPenalty(line, pattern2);
        }
        int dark = 0;
        for (int y = 0; y < size; y++) {
            for (int x = 0; x < size; x++) {
                dark += m[y][x];
            }
        }
        int percentage = dark * 100 / (size * size);
        return total + Math.abs(percentage - 50) / 5 * 10;
    }

    /**
     * Returns the penalty of runs of five or more equal modules.
     */
    private static int runPenalty(int[] line) {
        int p = 0;
        int run = 0;
        int previous = -1;
        for (int v : line) {
            if (v == previous) {
                run++;
            } else {
                if (run >= 5) {
                    p += 3 + run - 5;
                }
                previous = v;
                run = 1;
            }
        }
        if (run >= 5) {
            p += 3 + run - 5;
        }
        return p;
    }

    /**
     * Returns the penalty of finder-like patterns in a line.
     */
    private static int finderPenalty(int[] line, int[] pattern) {
        int n = 0;
        for (int i = 0; i + pattern.length <= line.length; i++) {
            boolean match = true;
            for (int j = 0; j < pattern.length; j++) {
                if (line[i + j] != pattern[j]) {
                    match = false;
                    break;
                }
            }
            if (match) {
                n++;
            }
        }
        return n * 40;
    }
}
