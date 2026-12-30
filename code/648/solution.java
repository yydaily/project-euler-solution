class Solver {
    static int extra(int i, int p) {
        // At most eight factors may contribute coefficients divisible by p.
        int power = 1, free = 8, cost = 0;
        while (power <= i/p) power *= p;
        for (; power > 1; power /= p) {
            int count = i/power;
            int omit = Math.min(count, free);
            cost += (count-omit)*(p == 2 ? power : 4*(power/5));
            free -= omit;
        }
        return cost;
    }

    static long solve(int n) {
        final int mod = 1000000000;
        long[] power = new long[n+1], term = new long[n+1], skip = new long[n+1];
        power[0] = term[0] = 1;
        power[1] = term[1] = mod-1;
        long total = 0; // The coefficients of the first term 1-rho sum to zero.
        int previous = 0;
        for (int i = 1; i <= n; ++i) {
            int start = i+Math.min(extra(i, 2), extra(i, 5));
            if (start > n) break;
            // B_i - B_(i-1) = rho*(1-rho)^(2*i-1).
            for (int j = 1; j <= n; ++j) skip[j] = (skip[j]+power[j-1])%mod;
            for (int j = n; j >= start; --j) {
                long value = 0;
                for (int k = 1; k <= j-previous && k <= 2*i; ++k) {
                    value += term[j-k]*skip[k];
                    if (k%8 == 0) value %= mod;
                }
                term[j] = value%mod;
                total += term[j];
            }
            previous = start;
            for (int pass = 0; pass < 2; ++pass)
                for (int j = n; j >= 1; --j)
                    power[j] = (power[j]+mod-power[j-1])%mod;
        }
        return total%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
