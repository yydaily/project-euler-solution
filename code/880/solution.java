class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static final long mod = 1031L * 1031 * 1031 + 2;

    static long solve(long n) {
        int bound = 1;
        while ((long)bound * bound * bound * bound <= 4*n) ++bound;
        boolean[] cube = new boolean[12*bound + 1];
        for (int i = 1; i*i*i <= 12*bound; ++i) cube[i*i*i] = true;

        long sum = 0;
        for (int b = 1; b < bound; ++b) {
            int div = b % 2 == 0 ? 4 : 1;
            for (int a = 1; a < 2*b + bound; ++a) {
                long u = b + 4*a, v = Math.abs(a - 2*b);
                long x = b*u*u*u / div;
                if (x > n) break;
                long y = 4L*a*v*v*v / div;
                if (y == 0 || y > n || gcd(a,b) != 1) continue;
                if (div == 1 ? cube[b] && cube[4*a] : cube[2*b] && cube[a]) continue;

                long q = n / Math.max(x, y);
                long t = (long)Math.sqrt(q);
                while ((t+1)*(t+1) <= q) ++t;
                while (t*t > q) --t;
                long h = t*(t+1)/2, k = 2*t+1;
                if (k % 3 == 0) k /= 3;
                else h /= 3;
                sum = (sum + (x+y) % mod * (h % mod * k % mod)) % mod;
            }
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L));
    }
}
