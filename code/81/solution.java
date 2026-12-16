import java.io.BufferedReader;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.StringTokenizer;

class Solver {
    public static void main(String[] args) throws IOException {
        Path input = Path.of("in");
        if (!Files.exists(input))
            input = Path.of("code/81/in");
        try (BufferedReader reader = Files.newBufferedReader(input)) {
            StringTokenizer row = new StringTokenizer(reader.readLine());
            int[] best = new int[row.countTokens()];
            for (int col = 0; col < best.length; col++)
                best[col] = Integer.parseInt(row.nextToken()) + (col == 0 ? 0 : best[col - 1]);

            String line;
            while ((line = reader.readLine()) != null) {
                row = new StringTokenizer(line);
                best[0] += Integer.parseInt(row.nextToken());
                for (int col = 1; col < best.length; col++)
                    best[col] = Integer.parseInt(row.nextToken()) + Math.min(best[col], best[col - 1]);
            }
            System.out.println(best[best.length - 1]);
        }
    }
}
