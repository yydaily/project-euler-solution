class Solver {
    static final long MOD = 123454321;
    static java.util.List<Integer> primes = new java.util.ArrayList<>();
    static long[] values = new long[1024];
    static int count;

    static void visit(long x, int start, long limit) {
        if (count == values.length) values = java.util.Arrays.copyOf(values, 2*count);
        values[count++] = x;
        if (x % 2 != 0) return;
        long half = x/2, largest = limit/half;
        for (int j = start; j < primes.size(); ++j) {
            int p = primes.get(j);
            if (p > largest) break;
            visit(half*p, j, limit);
        }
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
        for (int bound = 1; ; bound = bound*2 < rank ? bound*2 : rank) {
            count = 0;
            for (long x = unit; x <= unit*bound; x *= 2) visit(x, 0, unit*bound);
            if (count < rank) continue;
            java.util.Arrays.sort(values, 0, count);
            long answer = values[rank-1] % MOD, base = 2;
            for (int e = factors-shift; e > 0; e /= 2) {
                if (e%2 == 1) answer = answer*base % MOD;
                base = base*base % MOD;
            }
            return answer;
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 1000000));
    }
}
