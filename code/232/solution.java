class Solver {
    static double winProbability(int target) {
        // Rows are points still needed by Player 1. Player 2 moves next.
        double[] prev = new double[target + 1];
        double[] row = new double[target + 1];
        for (int a = 1; a <= target; ++a) {
            for (int b = 1; b <= target; ++b) {
                double best = 0;
                for (int gain = 1; ; gain *= 2) {
                    // Eliminate the self-loop where neither player scores.
                    double success = gain >= b ? 2.0 : row[b - gain] + prev[b - gain];
                    int odds = 2 * gain - 1;
                    best = Math.max(best, (success + odds * prev[b]) / (odds + 2));
                    if (gain >= b) break;
                }
                row[b] = best;
            }
            double[] temp = prev;
            prev = row;
            row = temp;
        }
        // Player 1 takes the opening toss.
        return (prev[target] + row[target]) / 2;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", winProbability(100));
    }
}
