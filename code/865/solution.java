class Solver {
    static long solve(int n) {
        final long mod = 998244353;
        long inner = 1, all = 1, den = 1, total = 0;
        for (long k = 1; k <= n/3; ++k) {
            // Keep a_k, b_k and the partial sum of b_k over a common denominator.
            long scale = 2*k*(2*k+1)%mod;
            long correction = 180*(13*k-2)*(2*k+1)%mod;
            all = (1000*scale%mod*all - correction*inner%mod + mod)%mod;
            inner = 27*(3*k-2)*(3*k-1)%mod*inner%mod;
            total = (scale*total + all)%mod;
            den = scale*den%mod;
        }
        long answer = 9*total%mod, base = 10*den%mod;
        for (long e = mod-2; e > 0; e /= 2) {
            if (e%2 == 1) answer = answer*base%mod;
            base = base*base%mod;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
