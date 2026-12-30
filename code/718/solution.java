class Solver {
    static long inverse(long x, long m) {
        long a = m, b = x, u = 0, v = 1;
        while (b != 0) {
            long q = a / b, r = a % b, w = u - q * v;
            a = b;
            b = r;
            u = v;
            v = w;
        }
        return (u % m + m) % m;
    }

    static long solve(int p) {
        final long mod = 1000000007;
        long a = 1, b = 1, c = 1;
        for (int j = 0; j < p; ++j) {
            a *= 17;
            b *= 19;
            c *= 23;
        }
        long step = b*inverse(c, a)%a, jump = c*inverse(b, a)%a;
        java.util.ArrayList<Long> starts = new java.util.ArrayList<>();
        starts.add(0L);
        for (long k = 1; ; ++k) {
            long i = k*jump%a;
            if (i*b < k*c) break;
            starts.add(i);
        }
        starts.sort(null);
        starts.add(a);

        // Sum 12*a*G over arithmetic runs of first reachable values.
        long total = a*(a-1)%mod*(a+1)%mod;
        for (int j = 0; j+1 < starts.size(); ++j) {
            long left = starts.get(j), m = starts.get(j+1)-left;
            long first = a+b+c+left*step%a*c;
            long u = m*(m-1)%mod*b%mod;
            total = (total + 6*m%mod*(first%mod)%mod*((first-a)%mod)
                     + 3*u%mod*((2*first-a)%mod) + u*(2*m-1)%mod*b)%mod;
        }
        return total*inverse(12*a, mod)%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(6));
    }
}
