class Solver {
    static int pop(int n) {
        return Integer.bitCount(n);
    }

    static long solve(int limit) {
        java.util.ArrayList<Long> sides = new java.util.ArrayList<>();
        long[] power = new long[24];
        power[0] = 1;
        for (int i = 1; i < 24; i++) power[i] = 3*power[i-1];
        java.math.BigInteger best = java.math.BigInteger.ZERO;
        long perimeter = 0, total = 0;
        for (int n = 1; n <= limit; n++) {
            long x = (1L << pop(3*n))+power[pop(n)]+pop(n+1);
            int i = 0, hi = sides.size();
            while (i < hi) {
                int mid = (i+hi)/2;
                if (sides.get(mid) < x) i = mid+1;
                else hi = mid;
            }
            if (i+3 >= sides.size() || sides.get(i+3) != x) {
                sides.add(i, x);
                for (int j = i < 3 ? 0 : i-3; j <= i && j+3 < sides.size(); j++) {
                    long p = 0;
                    for (int k = j; k < j+4; k++) p += sides.get(k);
                    if (p <= 2*sides.get(j+3)) continue;
                    // Exact product of the four factors in 16 times the squared area.
                    java.math.BigInteger score = java.math.BigInteger.ONE;
                    for (int k = j; k < j+4; k++) {
                        long factor = p-2*sides.get(k);
                        score = score.multiply(java.math.BigInteger.valueOf(factor));

                    }
                    int cmp = score.compareTo(best);
                    if (cmp > 0 || (cmp == 0 && p > perimeter)) {
                        best = score;
                        perimeter = p;
                    }
                }
            }
            total += perimeter;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(3000000));
    }
}
