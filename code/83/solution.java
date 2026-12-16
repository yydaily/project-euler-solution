import java.io.BufferedReader;
import java.io.IOException;
import java.io.StreamTokenizer;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;
import java.util.Comparator;
import java.util.PriorityQueue;

class Solver {
    private static int readInt(StreamTokenizer input) throws IOException {
        if (input.nextToken() != StreamTokenizer.TT_NUMBER)
            throw new IOException("Missing matrix value");
        return (int) input.nval;
    }

    public static void main(String[] args) throws IOException {
        Path path = Path.of("in");
        if (!Files.exists(path))
            path = Path.of("code/83/in");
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

    private record State(int cost, int row, int col) {}

    private static int minPath(int[][] grid) {
        int n = grid.length;
        int[][] best = new int[n][n];
        for (int[] row : best)
            Arrays.fill(row, Integer.MAX_VALUE);
        best[0][0] = grid[0][0];
        PriorityQueue<State> queue = new PriorityQueue<>(Comparator.comparingInt(State::cost));
        queue.add(new State(best[0][0], 0, 0));
        int[] step = {-1, 0, 1, 0, -1};
        while (!queue.isEmpty()) {
            State current = queue.remove();
            int r = current.row(), c = current.col();
            if (current.cost() != best[r][c])
                continue;
            if (r == n - 1 && c == n - 1)
                return current.cost();
            for (int i = 0; i < 4; i++) {
                int x = r + step[i], y = c + step[i + 1];
                if (x < 0 || x >= n || y < 0 || y >= n)
                    continue;
                int candidate = current.cost() + grid[x][y];
                if (candidate < best[x][y]) {
                    best[x][y] = candidate;
                    queue.add(new State(candidate, x, y));
                }
            }
        }
        throw new IllegalStateException("Destination unreachable");
    }
}
