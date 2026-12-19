class Solver {
    static final long MOD = 100000000;

    static long triangle(long t) {
        if (t < 0) return 0;
        return ((t+1)%(2*MOD))*((t+2)%(2*MOD))/2%MOD;
    }

    static long rectangle(long a, long b, long c, long d, long t) {
        return triangle(t-a-c)-triangle(t-b-1-c)
             - triangle(t-a-d-1)+triangle(t-b-d-2);
    }

    static long overlap(long a, long b, long c, long d) {
        return Math.max(0L, Math.min(b,d)-Math.max(a,c)+1);
    }

    static long solve(long n) {
        // Each piece holds lower bound, upper bound, slope and intercept.
        var pieces = new java.util.ArrayList<long[]>();
        pieces.add(new long[]{0, 1, 0, 0});
        long total = n == 1 ? 1 : 3;
        for (long p = 1; 2*p < n; p *= 2) {
            pieces.add(new long[]{2*p, 3*p-1, 0, p});
            pieces.add(new long[]{3*p, 4*p-1, 1, -2*p});
            for (long[] q : pieces) {
                long low = 2*p+q[0], high = Math.min(n-1, 2*p+q[1]);
                if (q[0] >= 2*p || low > high) break;
                long s = q[2];
                for (long[] x : pieces) {
                    long a = x[0], b = x[1];
                    for (long[] y : pieces) {
                        long c = y[0], d = y[1];
                        if (a+c > high) break;
                        if (b+d < low) continue;
                        // Match the optimum p + h(x+y-2p).
                        long delta = (p+q[3]-2*p*s-x[3]-y[3])*(1-2*s);
                        if (x[2] == s && y[2] == s) {
                            if (delta == 0)
                                total += rectangle(a,b,c,d,high)-rectangle(a,b,c,d,low-1);
                        } else if (x[2] == y[2]) {
                            if (low <= delta && delta <= high)
                                total += overlap(a,b,delta-d,delta-c);
                        } else if (x[2] != s && a <= delta && delta <= b) {
                            total += overlap(c,d,low-delta,high-delta);
                        } else if (y[2] != s && c <= delta && delta <= d) {
                            total += overlap(a,b,low-delta,high-delta);
                        }
                    }
                }
            }
        }
        return (total%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.printf("%08d%n", solve(1000000000000L));
    }
}
