class Solver {
    public static void main(String[] args) {
        final int degree = 10;
        long[] last = new long[degree];
        long total = 0;
        for (int k = 1; k <= degree; k++) {
            long value = 1;
            for (int i = 0; i < degree; i++)
                value = 1 - k * value;

            // The next prediction is the sum of the updated right edge.
            long prediction = 0;
            for (int j = 0; j < k; j++) {
                long previous = last[j];
                last[j] = value;
                prediction += value;
                value -= previous;
            }
            total += prediction;
        }
        System.out.println(total);
    }
}
