class Solver {
    public static void main(String[] args) {
        final int limit = 20_000;
        int[] count = new int[limit + 1];
        for (int a = 1; 6 * a * a <= limit; a++) {
            for (int b = a; 2 * b * (2 * a + b) <= limit; b++) {
                int first = 2 * b * (2 * a + b), delta = 4 * (a + 2 * b);
                int step = 2 * (a + b);
                while (first <= limit) {
                    // With the layer fixed, increase c from b in unit steps.
                    for (int size = first; size <= limit; size += step)
                        count[size]++;
                    first += delta;
                    delta += 8;
                    step += 4;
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
