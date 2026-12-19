class Solver {
    static final int ROOT = 3162277, LIMIT = 10000000, SMALL = 50000;
    static int[] pi = new int[LIMIT+1], mu = new int[ROOT+1], least = new int[ROOT+1], primes = new int[ROOT+1];
    static int[][] table;
    static int size = 0;

    static void prepare() {
        java.util.Arrays.fill(mu, 1);
        for (int p = 2; p <= LIMIT; ++p) {
            if (pi[p] != 0) {
                pi[p] = pi[p-1];
                continue;
            }
            pi[p] = pi[p-1] + 1;
            long square = (long)p*p;
            for (long j = square; j <= LIMIT; j += p) pi[(int)j] = -1;
            if (p > ROOT) continue;
            primes[size++] = p;
            for (int j = p; j <= ROOT; j += p) {
                mu[j] = -mu[j];
                if (least[j] == 0) least[j] = size;
            }
            for (long j = square; j <= ROOT; j += square) mu[(int)j] = 0;
        }
        table = new int[pi[999]+1][SMALL];
        for (int j = 0; j < SMALL; ++j) table[0][j] = j;
        for (int i = 1; i <= pi[999]; ++i)
            for (int j = 0; j < SMALL; ++j)
                table[i][j] = table[i-1][j] - table[i-1][j/primes[i-1]];
    }

    static long rough(long x, int i) {
        if (i == 0) return x;
        if (x < SMALL) return table[i][(int)x];
        return rough(x, i-1) - rough(x/primes[i-1], i-1);
    }

    static long countValid(long x, int i, int cap) {
        if (i > 0 && primes[i-1] >= 1000) {
            // At most two prime factors remain, possibly equal.
            long total = 1 + Math.max(0, pi[(int)x]-i);
            for (int j = i; j < size && (long)primes[j]*primes[j] <= x; ++j)
                total += pi[(int)(x/primes[j])] - j;
            return total;
        }

        long total = rough(x, i);
        for (int d = 2; (long)d*d <= x; ++d)
            if (mu[d] != 0 && least[d] > i)
                total += mu[d]*rough(x/d/d, i);

        for (int j = i; j < size && (long)primes[j]*primes[j] <= x; ++j) {
            int p = primes[j];
            long remaining = x/p/p;
            for (int e = 2; remaining > 0 && e <= cap; ++e) {
                total += countValid(remaining, j+1, e);
                remaining /= p;
            }
        }
        return total;
    }

    static long solve() {
        prepare();
        return countValid(10000000000000L, 0, 43);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
