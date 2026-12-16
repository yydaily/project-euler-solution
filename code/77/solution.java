class Solver {
    public static void main(String[] args) {
        for (int limit = 16; ; limit *= 2) {
            boolean[] composite = new boolean[limit + 1];
            long[] ways = new long[limit + 1];
            ways[0] = 1;
            for (int p = 2; p <= limit; p++) {
                if (composite[p])
                    continue;
                for (int m = p * p; m <= limit; m += p)
                    composite[m] = true;
                for (int sum = p; sum <= limit; sum++)
                    ways[sum] += ways[sum - p];
            }

            for (int n = 2; n <= limit; n++) {
                if (ways[n] > 5000) {
                    System.out.println(n);
                    return;
                }
            }
        }
    }
}
