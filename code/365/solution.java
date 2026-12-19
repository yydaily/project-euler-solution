class Solver {
    static boolean oddPrime(int p) {
        for (int d = 3; d * d <= p; d += 2)
            if (p % d == 0) return false;
        return true;
    }

    static int inverse(int x, int p) {
        int r = 1;
        for (int e = p - 2; e > 0; e /= 2) {
            if (e % 2 == 1) r = r * x % p;
            x = x * x % p;
        }
        return r;
    }

    static int lucas(long n, long k, int p) {
        int num = 1, den = 1;
        while (k > 0) {
            int a = (int) (n % p), b = (int) (k % p);
            if (b > a) return 0;
            for (int j = 1; j <= b; ++j) {
                num = num * (a - j + 1) % p;
                den = den * j % p;
            }
            n /= p;
            k /= p;
        }
        return num * inverse(den, p) % p;
    }

    public static void main(String[] args) {
        int[] p = new int[5000], residue = new int[5000];
        int size = 0;
        for (int q = 1001; q < 5000; q += 2) {
            if (!oddPrime(q)) continue;
            p[size] = q;
            residue[size++] = lucas(1000000000000000000L, 1000000000, q);
        }
        int[][] inv = new int[size][size], digit = new int[size][size];
        for (int j = 0; j < size; ++j) {
            for (int i = 0; i < j; ++i) {
                inv[i][j] = inverse(p[i], p[j]);
                digit[i][j] = (residue[j] - residue[i] + p[j]) * inv[i][j] % p[j];
            }
        }

        // x = residue[i] + p[i] * (digit[i][j] + p[j] * last).
        long total = 0;
        for (int i = 0; i < size; ++i) {
            for (int j = i + 1; j < size; ++j) {
                int a = digit[i][j];
                long base = residue[i] + p[i] * a, step = p[i] * p[j];
                for (int k = j + 1; k < size; ++k) {
                    int last = (digit[i][k] - a + p[k]) * inv[j][k] % p[k];
                    total += base + step * last;
                }
            }
        }
        System.out.println(total);
    }
}
