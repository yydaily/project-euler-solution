import java.io.BufferedReader;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;

class Solver {
    static boolean containsOrigin(int[] p) {
        int ab = p[0] * p[3] - p[1] * p[2];
        int bc = p[2] * p[5] - p[3] * p[4];
        int ca = p[4] * p[1] - p[5] * p[0];
        return (ab > 0 && bc > 0 && ca > 0) || (ab < 0 && bc < 0 && ca < 0);
    }

    public static void main(String[] args) throws IOException {
        Path input = Path.of("in");
        if (!Files.exists(input))
            input = Path.of("code/102/in");
        int count = 0;
        try (BufferedReader reader = Files.newBufferedReader(input)) {
            String row;
            while ((row = reader.readLine()) != null) {
                if (row.isBlank())
                    continue;
                int[] p = Arrays.stream(row.split(",")).mapToInt(Integer::parseInt).toArray();
                if (containsOrigin(p))
                    count++;
            }
        }
        System.out.println(count);
    }
}
