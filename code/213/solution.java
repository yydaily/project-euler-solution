import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        final int side = 30, cells = side * side;
        int[][] neighbors = new int[cells][4];
        int[] degree = new int[cells];
        int[][] groups = new int[2][cells / 2];
        int[] size = new int[2];
        for (int i = 0; i < cells; i++) {
            int color = (i / side + i % side) % 2;
            groups[color][size[color]++] = i;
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
                double[] prob = new double[cells];
                int color = (r + c) % 2;
                prob[r * side + c] = 1;
                for (int step = 0; step < 50; step++) {
                    // Each update reads only the opposite color.
                    color ^= 1;
                    for (int i : groups[color]) {
                        double sum = 0;
                        for (int k = 0; k < degree[i]; k++) sum += prob[neighbors[i][k]];
                        prob[i] = sum / degree[i];
                    }
                }
                double empty = 1;
                for (int i : groups[color]) empty *= 1 - prob[i];
                expected += (r == c ? 4 : 8) * empty;
            }
        }
        System.out.printf(Locale.ROOT, "%.6f%n", expected);
    }
}
