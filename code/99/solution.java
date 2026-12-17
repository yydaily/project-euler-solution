import java.io.BufferedReader;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.StringTokenizer;

class Solver {
    public static void main(String[] args) throws IOException {
        Path input = Path.of("in");
        if (!Files.exists(input))
            input = Path.of("code/99/in");

        double best = -1;
        int line = 0, answer = 0;
        try (BufferedReader reader = Files.newBufferedReader(input)) {
            String row;
            while ((row = reader.readLine()) != null) {
                line++;
                StringTokenizer pair = new StringTokenizer(row, ", \t");
                int base = Integer.parseInt(pair.nextToken());
                int exponent = Integer.parseInt(pair.nextToken());
                double score = exponent * Math.log(base);
                if (score > best) {
                    best = score;
                    answer = line;
                }
            }
        }
        System.out.println(answer);
    }
}
