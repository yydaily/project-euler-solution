class Solver {
    static final long MOD = 1000000007;

    static long numerator(long n, int k, int b, long power, int used) {
        if (used == k || power >= n) {
            long product = 1;
            for (int i = 1; i <= k; ++i)
                product = product*((n+i)%MOD)%MOD;
            return product;
        }
        long next = power*b;
        return (numerator(n, k, b, next, used+1)
                - numerator(n-power-1, k, b, next, used+1))%MOD;
    }

    static long count(long n, int k, int b) {
        long[] caps = new long[k+1], inv = new long[k+2];
        long left = n, power = b;
        int m = 0;
        while (m < k && power < n) {
            caps[m++] = power+1;
            left -= power;
            power *= b;
        }
        inv[1] = 1;
        for (int j = 2; j <= k; ++j) inv[j] = MOD-MOD/j*inv[(int)(MOD%j)]%MOD;
        if (left < 0) {
            long value = numerator(n, k, b, b, 0)+MOD;
            for (int j = 1; j <= k; ++j) value = value*inv[j]%MOD;
            return value%MOD;
        }

        // Each effective bound removes one degree from the target.
        int r = k-m;
        caps[m] = left+r;
        long[] coeff = new long[r+1], row = new long[r+2];
        coeff[0] = 1;
        for (int i = 0; i <= m; ++i) {
            int offset = i < m ? 1 : 0;
            row[0] = 1;
            for (int j = 1; j <= r+offset; ++j)
                row[j] = row[j-1]*((caps[i]-j+1)%MOD)%MOD*inv[j]%MOD;
            for (int j = r; j >= 0; --j) {
                long sum = 0;
                for (int h = 0; h <= j; ++h)
                    sum = (sum+coeff[j-h]*row[h+offset])%MOD;
                coeff[j] = sum;
            }
        }
        return coeff[r];
    }

    static long solve() {
        long total = 0, n = 1;
        for (int k = 1; k <= 15; ++k) {
            n *= 10;
            if (k >= 10) total += count(n, k, k);
        }
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
