class Solver {
    static final long MOD = 123454321;
    static java.util.List<Integer> primes = new java.util.ArrayList<>();
    static int count;

    static void visit(long x, int start, long limit) {
        if (x%2 != 0) return;
        long half = x/2, twice = 2*limit/half;
        int stop = start, right = primes.size();
        while (stop < right) {
            int mid = (stop+right)/2;
            if (primes.get(mid) <= twice/2) stop = mid+1;
            else right = mid;
        }
        count += stop-start;  // All children, including leaves.
        if (half%2 != 0) return;
        for (int j = start; j < stop; ++j) {
            long p = primes.get(j);
            if (p*p > twice) break;
            visit(half*p, j, limit);
        }
    }

    static int countUpTo(long unit, long limit) {
        count = 0;
        for (long x = unit; x <= limit; x *= 2) {
            ++count;
            visit(x, 0, limit);
        }
        return count;
    }

    static long solve(int factors, int rank) {
        primes.clear();
        boolean[] composite = new boolean[2*rank+1];
        for (int p = 3; p <= 2*rank; p += 2) {
            if (composite[p]) continue;
            primes.add(p);
            if (p <= 2*rank/p)
                for (int i = p*p; i <= 2*rank; i += p+p) composite[i] = true;
        }
        // At most 34 odd factors when rank <= 10^6.
        int shift = factors < 34 ? factors : 34;
        long unit = 1L << shift;
        long lo = unit-1, hi = unit;
        while (countUpTo(unit, hi) < rank) {
            lo = hi;
            hi = Math.min(2*hi, rank*unit);
        }
        while (hi-lo > 1) {
            long mid = (lo+hi)/2;
            if (countUpTo(unit, mid) >= rank) hi = mid;
            else lo = mid;
        }
        long answer = hi%MOD, base = 2;
        for (int e = factors-shift; e > 0; e /= 2) {
            if (e%2 == 1) answer = answer*base % MOD;
            base = base*base % MOD;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 1000000));
    }
}
