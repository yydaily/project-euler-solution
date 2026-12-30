class Solver {
    static final long mod = 1000000000L;

    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long[][] coefficients() {
        // Add each term where its remainder indicator first becomes true.
        long[][] table = new long[25][4];
        for (int a = 1; a <= 24; ++a) {
            for (int b = 1; b <= 24; ++b) {
                int first = gcd(6 * gcd(4, 6 + a), 2 * (7 + 3 * a + b));
                for (int c = 1; c <= 24; ++c) {
                    int weight = gcd(first, 1 + a + b + c);
                    int hi = Math.max(a, Math.max(b, c));
                    int mid = a + b + c - Math.min(a, Math.min(b, c)) - hi;
                    table[0][3] += weight;
                    table[a][2] += weight;
                    table[b][2] += weight;
                    table[c][2] += weight;
                    table[mid][1] += weight;
                    table[hi][1] += 2 * weight;
                    table[hi][0] += weight;
                }
            }
        }
        for (int r = 1; r < 24; ++r)
            for (int j = 0; j < 4; ++j) table[r][j] += table[r-1][j];
        return table;
    }

    static final long[][] COEFF = coefficients();

    static long sumGcd(long n) {
        long total = 0;
        for (int j = 3; j >= 0; --j)
            total = (total * (n / 24) + COEFF[(int) (n % 24)][j]) % mod;
        return total;
    }

    static long[][] multiply(long[][] a, long[][] b, int size) {
        long[][] result = new long[size][size];
        for (int i = 0; i < size; i++) {
            for (int k = 0; k < size; k++) {
                long factor = a[i][k];
                if (factor != 0) {
                    for (int j = 0; j < size; j++) {
                        result[i][j] = (result[i][j] + factor * b[k][j]) % mod;
                    }
                }
            }
        }
        return result;
    }

    static long[][] power(long[][] base, long exponent, int size) {
        long[][] result = new long[size][size];
        for (int i = 0; i < size; i++) {
            result[i][i] = 1;
        }
        while (exponent > 0) {
            if ((exponent & 1) != 0) {
                result = multiply(result, base, size);
            }
            exponent >>= 1;
            if (exponent > 0) {
                base = multiply(base, base, size);
            }
        }
        return result;
    }

    public static void main(String[] args) {
        long limit = 1234567890123L;
        // F_i 模 24 的周期是 24。固定下标模 24 后，S(F_i) 是 F_i 的三次多项式。
        // 每隔 24 项，特征根为 u^j (-3 <= j <= 3)，其中 u+1/u=L_24。
        // 求前缀和再乘一个 (x-1)，得到 8 阶递推。
        long trace = 103682L;
        long[] poly = new long[9];
        poly[0] = 1;
        poly[1] = mod - 2;
        poly[2] = 1;
        int degree = 2;
        long previous = 2L;
        long current = trace;
        for (int j = 1; j < 4; j++) {
            long[] next = new long[9];
            for (int k = 0; k < degree + 1; k++) {
                next[k] = (next[k] + poly[k]) % mod;
                next[k + 1] = (next[k + 1] + (mod - current) * poly[k]) % mod;
                next[k + 2] = (next[k + 2] + poly[k]) % mod;
            }
            poly = next;
            degree += 2;
            long following = (trace * current - previous + mod) % mod;
            previous = current;
            current = following;
        }
        long[] initial = new long[8];
        int remainder = (int) (limit % 24);
        long a = 1L;
        long b = 1L;
        long sum = 0L;
        for (int i = 2; i < remainder + 7 * 24 + 1; i++) {
            sum = (sum + sumGcd(b)) % mod;
            if (i % 24 == remainder) {
                initial[(i - remainder) / 24] = sum;
            }
            long next = (a + b) % (24 * mod);
            a = b;
            b = next;
        }
        long[][] shift = new long[8][8];
        for (int i = 0; i < 7; i++) {
            shift[i][i + 1] = 1;
        }
        for (int i = 0; i < 8; i++) {
            shift[7][i] = (mod - poly[i]) % mod;
        }
        long[][] jump = power(shift, limit / 24, 8);
        long result = 0L;
        for (int i = 0; i < 8; i++) {
            result = (result + jump[0][i] * initial[i]) % mod;
        }
        System.out.println(result);
    }
}
