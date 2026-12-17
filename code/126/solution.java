class Solver {
    public static void main(String[] args) {
        final int limit = 20_000;
        int[] count = new int[limit + 1];
        for (int a = 1; 6 * a * a <= limit; a++) {
            for (int b = a; 2 * b * (2 * a + b) <= limit; b++) {
                int maxC = (limit / 2 - a * b) / (a + b);
                for (int c = b; c <= maxC; c++) {
                    int size = 2 * (a * b + (a + b) * c);
                    // The difference between consecutive layers grows by eight.
                    int delta = 4 * (a + b + c);
                    while (size <= limit) {
                        count[size]++;
                        size += delta;
                        delta += 8;
                    }
                }
            }
        }
        for (int n = 2; n <= limit; n += 2) {
            if (count[n] == 1000) {
                System.out.println(n);
                return;
            }
        }
        throw new IllegalStateException("Increase the layer limit");
    }
}
