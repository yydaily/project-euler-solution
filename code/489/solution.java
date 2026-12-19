class Solver {
    static long inverse(long a, long m) {
        long x = 1, y = 0;
        while (m != 0) {
            long q = a/m, r = a%m, z = x-q*y;
            a = m;
            m = r;
            x = y;
            y = z;
        }
        return x;
    }

    static long cube(long n, long mod) {
        n %= mod;
        return n*n%mod*n%mod;
    }

    static long first(long a, long b) {
        int[] primes = {2,3,5,7,11,13,17};
        long step = a*a*a*a*a*a+27*b*b;
        for (int p : primes)
            if (6*a%p == 0)
                while (step%p == 0) step /= p;
        long root = -(a*a*a+3*b)*inverse(2*a*a,step)%step;
        var roots = new java.util.ArrayList<Long>();
        roots.add((root+step)%step);

        // At each exceptional prime keep all lifts attaining the highest power.
        for (int p : primes) {
            if (6*a%p != 0) continue;
            for (long power = p; ; power *= p) {
                var lifted = new java.util.ArrayList<Long>();
                for (long r : roots) {
                    for (long x = r; x < r+p*step; x += step) {
                        if ((cube(x,power)+b)%power == 0 && (cube(x+a,power)+b)%power == 0)
                            lifted.add(x);
                    }
                }
                if (lifted.isEmpty()) break;
                roots = lifted;
                step *= p;
            }
        }
        return java.util.Collections.min(roots);
    }

    static long solve() {
        long total = 0;
        for (int a = 1; a <= 18; a++)
            for (int b = 1; b <= 1900; b++) total += first(a,b);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
