class Solver {
    static final long MOD = 1000062031;

    static long power(long a, long e) {
        long v = 1;
        while (e > 0) {
            if (e%2 == 1) v = v*a%MOD;
            a = a*a%MOD;
            e /= 2;
        }
        return v;
    }

    static long solve(long t, int r) {
        // The binomial coefficients occupy disjoint blocks for t >= r.
        long[] row = new long[r+1];
        row[0] = 1;
        for (int i = 1; i <= r; ++i) {
            for (int j = i; j >= 1; --j) row[j] += row[j-1];
        }
        long ans = 1, factor = 1, previous = r*t+1;
        for (int j = r; j >= 0; --j) {
            for (int k = r; k >= 0; --k) {
                if (((row[j] >> k) & 1) == 0) continue;
                long pos = j*t+k;
                if (previous > pos+1) ans = ans*power(factor, previous-pos-1)%MOD;
                factor = (3+5*factor)%MOD;
                previous = pos;
            }
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000031L, 62));
    }
}
