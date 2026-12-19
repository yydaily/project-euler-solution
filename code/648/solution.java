class Solver {
    static long solve(int n) {
        final int mod = 1000000000;
        long[] power = new long[n+1], term = new long[n+1], skip = new long[n+1];
        power[0] = term[0] = 1;
        power[1] = term[1] = mod-1;
        long total = 0; // The coefficients of the first term 1-rho sum to zero.
        for (int i = 1; i <= n; ++i) {
            // B_i - B_(i-1) = rho*(1-rho)^(2*i-1).
            for (int j = 1; j <= n; ++j) skip[j] = (skip[j]+power[j-1])%mod;
            for (int j = n; j >= i; --j) {
                long value = 0;
                for (int k = 1; k <= j-i+1 && k <= 2*i; ++k) {
                    value += term[j-k]*skip[k];
                    if (k%8 == 0) value %= mod;
                }
                term[j] = value%mod;
                total += term[j];
            }
            term[i-1] = 0;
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
