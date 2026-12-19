class Solver {
    static long power(long a, long e, long p) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) result = result*a % p;
            a = a*a % p;
        }
        return result;
    }

    static long solve(long n, long p) {
        long a = 0, b = 1, bit = 1;
        while (bit <= n/2) bit *= 2;
        for (; bit > 0; bit /= 2) {
            long c = a*(2*b-a+p) % p;
            long d = (a*a+b*b) % p;
            if ((n & bit) == 0) {
                a = c;
                b = d;
            } else {
                a = d;
                b = (c+d) % p;
            }
        }
        // (a,b) = (F_n,F_{n+1})
        long t = power(2, n, p), sign = n%2 == 0 ? 1 : -1;
        long num = ((b-a+p)*t-sign+p) % p;
        long den = (t*t%p - (2*b-a+p)*t%p + sign+p) % p;
        long q = num*power(den, p-2, p) % p;
        return q == 0 ? p : q;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L, 1000000009));
    }
}
