class Solver {
    static long[] fib = new long[80];

    // x >= y and u*x + v*y = 1. Return n if this prefix cannot work.
    static long search(long n, long x, long y, long u, long v, int k) {
        if (x*fib[k+1] + y*fib[k] < n || x+k*y > n) return n;
        if (x >= fib[k+1]) {
            long b = ((n%x)*v%x + x)%x;
            if (b == 0) b = x;
            if (b > fib[k+1]) return n;
            long a = (n-b*y)/x;
            if (a < 1 || a > fib[k+1]) return n;

            // Decode the remaining additions from the coefficient pair.
            while (k > 1 && a != b) {
                long old = x;
                x += y;
                if (a > b) {
                    long prev = a; a = b; b = prev - b;
                    y = old;
                } else {
                    b -= a;
                }
                --k;
            }
            return k == 1 && a == 1 && b == 1 ? y : n;
        }

        long best = search(n, x+y, x, v, u-v, k-1);
        if (x == y) return best;
        long other = search(n, x+y, y, u, v-u, k-1);
        return best < other ? best : other;
    }

    static long solve(long n) {
        fib[1] = 1;
        for (int i = 2; i < 80; ++i) fib[i] = fib[i-1] + fib[i-2];
        for (int k = 1; k < 79; ++k) {
            long m = search(n, 1, 1, 0, 1, k);
            if (m < n) return m;
        }
        return -1;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000039L));
    }
}
