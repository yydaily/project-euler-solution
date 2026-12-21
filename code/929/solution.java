class Solver {
    static long solve(int n) {
        final long mod = 1111124111, half = mod/2;
        long[] coeff = new long[n+1], f = new long[n+1];
        long prev = 0, term = 1;
        for (int k = 1; k <= n; ++k) {
            for (int j = k; j <= n; j += k) coeff[j] += term;
            long next = (prev-term+mod) % mod;
            prev = term;
            term = next;
        }
        for (int i = 1; i <= n; ++i) coeff[i] = (coeff[i]+half) % mod - half;

        // Centered residues allow 24 products per reduction in signed 64 bits.
        f[0] = 1;
        for (int i = 1; i <= n; ++i) {
            long acc = 0;
            for (int start = 0; start < i; start += 24) {
                int end = Math.min(i, start+24);
                for (int j = start; j < end; ++j) acc += f[j]*coeff[i-j];
                acc %= mod;
            }
            if (acc > half) acc -= mod;
            if (acc < -half) acc += mod;
            f[i] = acc;
        }
        return (f[n]+mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
