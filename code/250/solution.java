import java.util.Locale;

class Solver {
    static final int SIZE = 250;
    static final long BASE = 100_000_000L, MOD = BASE * BASE;

    static int residue(int n) {
        int value = 1, power = n % SIZE;
        for (int e = n; e > 0; e >>= 1) {
            if ((e & 1) != 0) value = value * power % SIZE;
            power = power * power % SIZE;
        }
        return value;
    }

    // Split each coefficient into two 8-digit parts to avoid overflow.
    static long product(long x, long y) {
        long low = (x % BASE) * (y % BASE);
        long cross = (x / BASE) * (y % BASE) + (x % BASE) * (y / BASE);
        return (low + (cross % BASE) * BASE) % MOD;
    }

    static long[] combine(long[] a, long[] b) {
        long[] result = new long[SIZE];
        for (int i = 0; i < SIZE; ++i) {
            for (int j = 0; j < SIZE; ++j) {
                int k = (i + j) % SIZE;
                result[k] = (result[k] + product(a[i], b[j])) % MOD;
            }
        }
        return result;
    }

    public static void main(String[] args) {
        // i^i mod 250 repeats every 500 terms. Keep the first 250 for the tail.
        long[] block = new long[SIZE], result = new long[SIZE];
        block[0] = 1;
        for (int i = 1; i <= 500; ++i) {
            int shift = residue(i);
            long[] next = new long[SIZE];
            for (int j = 0; j < SIZE; ++j) {
                next[j] = (block[j] + block[(j + SIZE - shift) % SIZE]) % MOD;
            }
            block = next;
            if (i == 250) result = block;
        }
        for (int repeats = 500; repeats > 0; repeats >>= 1) {
            if ((repeats & 1) != 0) result = combine(result, block);
            if (repeats > 1) block = combine(block, block);
        }
        System.out.printf(Locale.ROOT, "%016d%n", (result[0] + MOD - 1) % MOD);
    }
}
