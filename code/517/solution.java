class Solver {
    static boolean[] sieve(int start, int length) {
        boolean[] composite = new boolean[length];
        for (int d = 2; d*d < start+length; d++) {
            int first = Math.max(d*d, (start+d-1)/d*d);
            for (int i = first-start; i < length; i += d) composite[i] = true;
        }
        return composite;
    }

    static final int MOD = 1000000007;

    static int power(long base, int e) {
        long result = 1;
        while (e > 0) {
            if ((e&1) != 0) result = result*base%MOD;
            base = base*base%MOD;
            e >>= 1;
        }
        return (int)result;
    }

    static int ceilRoot(long x) {
        int y = (int)Math.sqrt(x);
        return (long)y*y < x ? y+1 : y;
    }

    static long solve(int start, int end) {
        int[] fact = new int[end];
        fact[0] = 1;
        for (int i = 1; i < end; i++)
            fact[i] = (int)((long)fact[i-1]*i%MOD);

        boolean[] composite = sieve(start+1, end-start-1);
        // Accumulate each binomial as a fraction and invert the denominator only once.
        long num = 0, den = 1;
        for (int p = start+1; p < end; p++) {
            if (composite[p-start-1]) continue;
            num = (num+den)%MOD;
            for (int j = 1; j*j <= p; ++j) {
                int i = p-ceilRoot((long)p*j*j);
                long divisor = (long)fact[i]*fact[j]%MOD;
                num = (num*divisor+den*fact[i+j])%MOD;
                den = den*divisor%MOD;
            }
        }
        return num*power(den, MOD-2)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000, 10010000));
    }
}
