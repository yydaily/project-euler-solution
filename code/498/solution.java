class Solver {
    static final long MOD = 999999937;

    static long inverse(long a) {
        long result = 1;
        for (long e = MOD-2; e > 0; e >>= 1) {
            if ((e&1) != 0) result = result*a%MOD;
            a = a*a%MOD;
        }
        return result;
    }

    static long choose(long n, long k) {
        // Lucas: one small binomial coefficient per base-MOD digit.
        long top = 1, bottom = 1;
        while (k > 0) {
            long a = n%MOD, b = k%MOD;
            if (b > a) return 0;
            if (a-b < b) b = a-b;
            for (long j = 1; j <= b; j++) {
                top = top*(a-j+1)%MOD;
                bottom = bottom*j%MOD;
            }
            n /= MOD;
            k /= MOD;
        }
        return top*inverse(bottom)%MOD;
    }

    static long coefficient(long n, long m, long d) {
        return choose(n,d)*choose(n-d-1,m-d-1)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(coefficient(10000000000000L, 1000000000000L, 10000));
    }
}
