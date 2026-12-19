class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long solve(int n) {
        // Index i represents 2*i+1.
        boolean[] composite = new boolean[n/2];
        composite[0] = true;
        for (int d = 3; d*d < n; d += 2)
            if (!composite[d/2])
                for (int i = d*d/2; i < n/2; i += d) composite[i] = true;

        long total = 0;
        for (int k = 2; k <= n/4; ++k) {
            // Odd k requires a=2, u=1 and even v.
            if (k%2 != 0 && k != 3) continue;
            for (int u = 1; k*(u+1)*(u+1) <= n; ++u) {
                if (k == 3 && u > 1) break;
                int a = k*u*u-1;
                if (a != 2 && composite[a/2]) continue;
                for (int v = u+1; k*v*v <= n; v += (k == 3 ? 2 : 1)) {
                    int b = k*u*v-1, c = k*v*v-1;
                    if (!composite[b/2] && !composite[c/2] && gcd(u,v) == 1)
                        total += a+b+c;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
