import java.io.BufferedReader;
import java.io.IOException;
import java.io.StreamTokenizer;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;

class Solver {
    private static int readInt(StreamTokenizer input) throws IOException {
        if (input.nextToken() != StreamTokenizer.TT_NUMBER)
            throw new IOException("Missing matrix value");
        return (int) input.nval;
    }

    public static void main(String[] args) throws IOException {
        Path path = Path.of("in");
        if (!Files.exists(path))
            path = Path.of("code/82/in");
        try (BufferedReader reader = Files.newBufferedReader(path)) {
            StreamTokenizer input = new StreamTokenizer(reader);
            int n = readInt(input);
            int[][] grid = new int[n][n];
            for (int[] row : grid)
                for (int col = 0; col < n; col++)
                    row[col] = readInt(input);
            System.out.println(minPath(grid));
        }
    }

    private static int minPath(int[][] grid) {
        int n = grid.length;
        int[] best = new int[n];
        for (int r = 0; r < n; r++)
            best[r] = grid[r][0];
        for (int c = 1; c < n; c++) {
            // Enter from the left or move down, then allow upward paths.
            best[0] += grid[0][c];
            for (int r = 1; r < n; r++)
                best[r] = grid[r][c] + Math.min(best[r], best[r - 1]);
            for (int r = n - 2; r >= 0; r--)
                best[r] = Math.min(best[r], best[r + 1] + grid[r][c]);
        }
        return Arrays.stream(best).min().getAsInt();
    }
}
