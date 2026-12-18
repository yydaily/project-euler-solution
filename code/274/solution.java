class Solver {
    public static void main(String[] args) {
        final int limit = 10000000;
        boolean[] composite = new boolean[limit];
        for (int p = 2; p * p < limit; ++p) {
            if (!composite[p]) {
                for (int j = p * p; j < limit; j += p) composite[j] = true;
            }
        }
        // Choose k so that k*p ends in 9.
        int[] multiplier = {0, 9, 0, 3, 0, 0, 0, 7, 0, 1};
        long sum = 0;
        for (int p = 3; p < limit; p += 2) {
            if (!composite[p] && p != 5) sum += (multiplier[p % 10] * p + 1) / 10;
        }
        System.out.println(sum);
    }
}
