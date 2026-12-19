class Solver {
    static final int MOD = 1000000007;
    static final int DEG = 50;
    static final int SMALL = 10000;
    static long[][] choose = new long[DEG+2][DEG+2];
    static long[] inv = new long[DEG+2];
    static long[][] sums = new long[SMALL+1][DEG+1], weights = new long[16][DEG+1];
    static long[] scratch = new long[DEG+1];
    static int[] primes = new int[1000000];
    static int count;

    static void powerSums(long q, long[] row) {
        row[0] = q%MOD;
        long x = (q+1)%MOD, value = x;
        for (int k = 1; k <= DEG; ++k) {
            value = value*x%MOD;
            long s = value-1;
            for (int j = 0; j < k; ++j) s -= choose[k+1][j]*row[j]%MOD;
            row[k] = (s%MOD+MOD)*inv[k+1]%MOD;
        }
    }

    static long visit(long q, int start, int level) {
        // q = floor(n/d). The shared scratch row is used before recursion.
        if (q > SMALL) powerSums(q, scratch);
        long[] row = q > SMALL ? scratch : sums[(int)q];
        long total = 0;
        for (int k = 1; k <= DEG; ++k) total += row[k]*weights[level][k]%MOD;
        for (int i = start; i < count; ++i) {
            long p = primes[i];
            if (p*p > q) break;
            long v = 1;
            for (int k = 1; k <= DEG; ++k) {
                v = v*p%MOD;
                long factor = (v-v*v%MOD+MOD)%MOD;
                weights[level+1][k] = weights[level][k]*factor%MOD;
            }
            for (long child = q/(p*p); child > 0; child /= p)
                total += visit(child, i+1, level+1);
        }
        return total%MOD;
    }

    static long solve() {
        final int limit = 1000000;
        boolean[] composite = new boolean[limit+1];
        count = 0;
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            primes[count++] = p;
            if (p <= limit/p)
                for (int i = p*p; i <= limit; i += p) composite[i] = true;
        }
        inv[1] = 1;
        choose[0][0] = 1;
        for (int i = 1; i <= DEG+1; ++i) {
            if (i > 1) inv[i] = MOD-MOD/i*inv[MOD%i]%MOD;
            choose[i][0] = 1;
            for (int j = 1; j <= i; ++j)
                choose[i][j] = (choose[i-1][j]+choose[i-1][j-1])%MOD;
        }
        for (int i = 1; i <= SMALL; ++i) powerSums(i, sums[i]);
        for (int k = 1; k <= DEG; ++k) weights[0][k] = 1;
        return visit((long)limit*limit, 0, 0);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
