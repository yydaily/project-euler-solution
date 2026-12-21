class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long solve(int n) {
        int[] sf = new int[n+1];
        for (int i = 1; i <= n; ++i) sf[i] = i;
        for (int i = 2; i*i <= n; ++i)
            for (int j = i*i; j <= n; j += i*i) sf[j] = sf[j/(i*i)];

        long total = 0;
        for (long u = 1; 4*u*u*u <= (long)n*n; ++u) {
            for (long v = u; ; ++v) {
                long high = n/(u+v);
                long bound = high*u/(u+2*v);
                long d = sf[(int)u]*v;
                if (d > high*bound) break;
                if (gcd(u,v) != 1) continue;
                for (long r = (d+high-1)/high; r <= bound; ++r) {
                    long h = gcd(r,d);
                    long base = d/h * sf[(int)(r/h)];
                    if (base > high) continue;
                    long low = (u+2*v)*r;
                    long left = (long)Math.sqrt((low-1)/(u*base));
                    long right = (long)Math.sqrt(high/base);
                    if (base % 2 == 1)
                        total += (right+r%2)/2 - (left+r%2)/2;
                    else if (r % 2 == 0)
                        total += right-left;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
