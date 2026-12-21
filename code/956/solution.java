class Solver {
    static final long MOD = 999999001;

    static long solve(int n, int m) {
        long[] sums = new long[m], next = new long[m], temp = new long[m];
        sums[0] = 1;
        for (int p = 2; p <= n; ++p) {
            boolean prime = true;
            for (int j = 2; j*j <= p; ++j)
                if (p % j == 0) prime = false;
            if (!prime) continue;

            int length = 1;
            for (int q = p; q <= n; q *= p) {
                for (int j = q; j <= n; j += q)
                    length += (n-j+1)*(n-j+2)/2;
            }

            int bit = 1;
            while (bit <= length/2) bit *= 2;
            int shift = 0;
            long weight = 1;
            for (int i = 0; i < m; ++i) next[i] = 0;
            for (; bit > 0; bit /= 2) {
                for (int i = 0; i < m; ++i)
                    temp[i] = (next[i] + weight * next[(i+m-shift)%m]) % MOD;
                long[] swap = next;
                next = temp;
                temp = swap;
                shift = 2*shift % m;
                weight = weight * weight % MOD;
                if ((length & bit) != 0) {
                    for (int i = 0; i < m; ++i)
                        next[i] = (next[i] + weight * sums[(i+m-shift)%m]) % MOD;
                    shift = (shift+1) % m;
                    weight = weight * p % MOD;
                }
            }
            long[] old = sums;
            sums = next;
            next = old;
        }
        return sums[0];
    }

    public static void main(String[] args) {
        System.out.println(solve(1000, 1000));
    }
}
