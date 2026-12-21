class Solver {
    static final int[] primes = {2,3,5,7,11,13,17,19,23,29,31,37,41,43,47};

    static long search(int i, int limit, long value, int[] row,
                     int degree, long best) {
        if (row[degree/2] >= 10000) return value;
        if (i == 15) return best;
        int[] next = row.clone();
        for (int e = 1; e <= limit && value <= (best-1)/primes[i]; ++e) {
            value *= primes[i];
            for (int j = 0; j <= degree; ++j) next[j+e] += row[j];
            best = search(i+1, e, value, next, degree+e, best);
        }
        return best;
    }

    static long solve() {
        int[] row = new int[64];
        row[0] = 1;
        return search(0, 62, 1, row, 0, Long.MAX_VALUE);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
