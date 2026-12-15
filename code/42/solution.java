import java.io.BufferedReader;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

class Solver {
    private static boolean isTriangle(long value) {
        // If value = n(n+1)/2, then 8*value + 1 = (2n+1)^2.
        long square = 8 * value + 1;
        long root = (long) Math.sqrt(square);
        return root * root == square;
    }

    public static void main(String[] args) throws IOException {
        Path path = Path.of("in");
        if (!Files.exists(path)) {
            path = Path.of("code/42/in");
        }

        int count = 0;
        try (BufferedReader input = Files.newBufferedReader(path)) {
            // Both the local list and the quoted CSV contain runs of uppercase letters.
            int letter;
            do {
                long value = 0;
                while ((letter = input.read()) >= 'A' && letter <= 'Z') {
                    value += letter - 'A' + 1;
                }
                if (value > 0 && isTriangle(value)) {
                    count++;
                }
            } while (letter != -1);
        }
        System.out.println(count);
    }
}
