import java.io.BufferedReader;
import java.io.StreamTokenizer;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;

class Solver {
    private static int nextInt(StreamTokenizer input) throws java.io.IOException {
        if (input.nextToken() != StreamTokenizer.TT_NUMBER)
            throw new java.io.IOException("Missing triangle value");
        return (int) input.nval;
    }

    public static void main(String[] args) throws java.io.IOException {
        Path path = Path.of("in");
        if (!Files.exists(path))
            path = Path.of("code/67/in");

        try (BufferedReader reader = Files.newBufferedReader(path)) {
            StreamTokenizer input = new StreamTokenizer(reader);
            int rows = nextInt(input);
            int[] best = new int[rows];
            for (int row = 0; row < rows; row++) {
                int left = 0;
                for (int col = 0; col <= row; col++) {
                    // Save the previous row's entry before overwriting it.
                    int above = best[col];
                    int parent = col == 0 ? above : (col == row ? left : Math.max(left, above));
                    best[col] = parent + nextInt(input);
                    left = above;
                }
            }
            System.out.println(Arrays.stream(best).max().orElseThrow());
        }
    }
}
