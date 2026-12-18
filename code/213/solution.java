import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        final int side = 30, cells = side * side;
        int[][] neighbors = new int[cells][4];
        int[] degree = new int[cells];
        for (int i = 0; i < cells; i++) {
            if (i >= side) neighbors[i][degree[i]++] = i - side;
            if (i + side < cells) neighbors[i][degree[i]++] = i + side;
            if (i % side > 0) neighbors[i][degree[i]++] = i - 1;
            if (i % side < side - 1) neighbors[i][degree[i]++] = i + 1;
        }

        double expected = 0;
        // Reflect into one quadrant, then across its diagonal.
        for (int r = 0; r < side / 2; r++) {
            for (int c = 0; c <= r; c++) {
                // prob[i] is the chance to reach this target starting from i.
                double[] prob = new double[cells], next = new double[cells];
                prob[r * side + c] = 1;
                for (int step = 0; step < 50; step++) {
                    for (int i = 0; i < cells; i++) {
                        double sum = 0;
                        for (int k = 0; k < degree[i]; k++) sum += prob[neighbors[i][k]];
                        next[i] = sum / degree[i];
                    }
                    double[] temp = prob;
                    prob = next;
                    next = temp;
                }
                double empty = 1;
                for (double p : prob) empty *= 1 - p;
                expected += (r == c ? 4 : 8) * empty;
            }
        }
        System.out.printf(Locale.ROOT, "%.6f%n", expected);
    }
}
