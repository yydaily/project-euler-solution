class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static void partition(int a, int b, int c, int[] count) {
        int root = (int)Math.sqrt(c), t = root, d = 1, m = 0;
        long q = 1, p = 0, u = 0, v = 1;
        while (t*q + u <= 100000000000000L) {
            long next = t*q + u;
            u = q;
            q = next;
            next = t*p + v;
            v = p;
            p = next;
            m = d*t - m;
            d = (c - m*m)/d;
            if (d == 0) break;
            t = (root + m)/d;
        }

        long n = a*b*q, x = b*q, y = x + a*q, z = y + p*a*b;
        // Trace the new boundaries. Only the four block counts matter.
        for (int j = 0; j < 3; ++j) {
            long i = n - z + (j == 0 ? 0 : j == 1 ? x : y);
            while (i != x && i != y && i != z) {
                if (i < x) {
                    ++count[0];
                    i = n - z + x - i;
                } else if (i < y) {
                    ++count[1];
                    i = n - z + x + y - i;
                } else if (i < z) {
                    ++count[2];
                    i = n + y - i;
                } else {
                    ++count[3];
                    i -= z;
                }
            }
        }
        long size = count[0] + count[1] + count[2] + count[3];
        if (d != 0 && (2*size + 4)*a*b >= q)
            throw new ArithmeticException("precision");
    }

    static int firstShift(byte[] sign, byte[] block,
                          int[] prefix, int size, int r) {
        int j = 0;
        for (int i = r == 0 ? 1 : 0; i < 2*size; ++i) {
            int bit = sign[i%size] ^ (block[i%size] < r ? 1 : 0);
            while (j > 0 && sign[j] != bit) j = prefix[j-1];
            if (sign[j] == bit) ++j;
            if (j == size) return i + 1 - size;
        }
        return -1;
    }

    static long flips(int a, int b, int c) {
        int[] count = {1, 1, 1, 1};
        partition(a, b, c, count);
        int x = count[0], y = x + count[1], z = y + count[2], rest = count[3];
        int n = z + rest;
        boolean[] seen = new boolean[n];
        byte[] sign = new byte[2*n], block = new byte[2*n];
        int[] prefix = new int[2*n];
        long step = 1;
        long[] times = {0, 0, 0};
        for (int start = 0; start < n; ++start) {
            if (seen[start]) continue;
            int i = start, parity = 0, size = 0;
            do {
                seen[i] = true;
                sign[size] = (byte)parity;
                if (i < z) parity ^= 1;
                if (i < x) {
                    block[size] = 0;
                    i = rest + x - 1 - i;
                } else if (i < y) {
                    block[size] = 1;
                    i = rest + x + y - 1 - i;
                } else if (i < z) {
                    block[size] = 2;
                    i = rest + y + z - 1 - i;
                } else {
                    block[size] = 3;
                    i -= z;
                }
                ++size;
            } while (i != start || parity != 0);

            for (i = 1; i < size; ++i) {
                int j = prefix[i-1];
                while (j > 0 && sign[i] != sign[j]) j = prefix[j-1];
                prefix[i] = j + (sign[i] == sign[j] ? 1 : 0);
            }
            // A cyclic period must tile the whole word.
            int period = size-prefix[size-1];
            if (size%period != 0) period = size;
            long next = step/gcd(step, period)*period;
            for (int r = 1; r <= 2; ++r) {
                if (times[r] < 0) continue;
                int shift = firstShift(sign, block, prefix, size, r);
                if (shift < 0) {
                    times[r] = -1;
                    continue;
                }
                long k = times[r];
                while (k < next && k%period != shift) k += step;
                times[r] = k < next ? k : -1;
            }
            step = next;
        }
        long best = 3*step;
        for (int r = 1; r <= 2; ++r)
            if (times[r] >= 0 && 3*times[r] + r < best) best = 3*times[r] + r;
        return best;
    }

    static long solve(int n) {
        long total = 0;
        for (int c = 11; c <= n; ++c)
            for (int b = 10; b < c; ++b)
                for (int a = 9; a < b; ++a)
                    total += flips(a, b, c);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(53));
    }
}
