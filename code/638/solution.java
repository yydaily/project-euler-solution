class Solver {
    static final int MOD = 1000000007;

    static long power(long a, int e) {
        long r = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) r = r*a%MOD;
            a = a*a%MOD;
        }
        return r;
    }

    static long paths(int a, int b, int k) {
        long num = 1, den = 1, lo = 1, hi = power(k, a);
        for (int i = 1; i <= b; ++i) {
            if (k == 1) {
                num = num*(a+i)%MOD;
                den = den*i%MOD;
            } else {
                lo = lo*k%MOD;
                hi = hi*k%MOD;
                num = num*(hi-1)%MOD;
                den = den*(lo-1)%MOD;
            }
        }
        if (den == 0) throw new ArithmeticException();
        return num*power(den, MOD-2)%MOD;
    }

    static long solve() {
        long total = 0;
        for (int k = 1, x = 10; k <= 7; ++k, x *= 10)
            total += paths(x+k, x+k, k);
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
