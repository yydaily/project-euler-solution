class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    // z = g*r*u^2, w = g*s*v^2. Sum all admissible g at once.
    static long tail(long x, long y, long r, long s, long limit) {
        // Since g and v are positive, s <= b < a+x+y and u <= limit.
        if (s >= r*limit*limit+x+y) return 0;
        long total = 0;
        for (long u = 1; r*u*u*u*u <= s*limit*limit; ++u) {
            long a = r*u*u;
            long v = (long)Math.sqrt(a/s);
            if (s*v*v < a) ++v;
            for (; u*v <= limit && s*v*v < Math.min(3*a, a+x+y); ++v) {
                long b = s*v*v;
                long lo = (y+a-1)/a, hi = limit/(u*v);
                if (b > a) hi = Math.min(hi, (x+y-1)/(b-a));
                int step = 1;
                if ((a+b)%2 == 1) {
                    if (lo%2 != (x+y)%2) ++lo;
                    step = 2;
                } else if ((x+y)%2 == 1) continue;
                if (lo > hi || gcd(a, b) != 1) continue;
                long count = (hi-lo)/step+1;
                long sum = count*(2*lo+(count-1)*step)/2;
                total += count*(x+y)+(a+b)*sum;
            }
        }
        return total;
    }

    static long solve(int n) {
        short[] root = new short[n+1];
        int[] prime = new int[n+1], divs = new int[256];
        for (int i = 1; i*i <= n; ++i)
            for (int j = i*i; j <= n; j += i*i) root[j] = (short)i;
        for (int i = 2; i <= n; ++i)
            if (prime[i] == 0)
                for (int j = i; j <= n; j += i) prime[j] = i;
        divs[0] = 1;
        long result = 0;
        for (int x = 1; x*x <= n; ++x) {
            for (int y = x; (long)x*y*y*y <= (long)n*n; ++y) {
                int m = root[x*y], h = x*y/(m*m), limit = n/(h*m);
                int length = 1;
                for (int q = h; q > 1; q /= prime[q]) {
                    for (int i = 0; i < length; ++i)
                        divs[length+i] = divs[i]*prime[q];
                    length *= 2;
                }
                for (int i = 0; i < length; ++i)
                    result += tail(x, y, divs[i], h/divs[i], limit);
            }
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
