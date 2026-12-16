import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

class Solver {
    static boolean allowed(int c) {
        return Character.isLetterOrDigit(c) || " ,.()[]?!;:-+*/'\"".indexOf(c) >= 0;
    }

    // Each column uses one key letter. Require a unique match for this text.
    static int columnSum(int[] counts) {
        int result = -1;
        for (int key = 'a'; key <= 'z'; key++) {
            int sum = 0;
            boolean valid = true;
            for (int code = 0; code < counts.length; code++) {
                if (counts[code] == 0) {
                    continue;
                }
                int plain = code ^ key;
                if (!allowed(plain)) {
                    valid = false;
                    break;
                }
                sum += counts[code] * plain;
            }
            if (valid) {
                if (result != -1) {
                    throw new IllegalArgumentException("Multiple matching key letters");
                }
                result = sum;
            }
        }
        if (result == -1) {
            throw new IllegalArgumentException("No matching key letter");
        }
        return result;
    }

    public static void main(String[] args) throws IOException {
        Path path = Path.of("in");
        if (!Files.exists(path)) {
            path = Path.of("code/59/in");
        }

        int[][] columns = new int[3][128];
        String[] tokens = Files.readString(path).trim().split("[,\\s]+");
        for (int i = 0; i < tokens.length; i++) {
            int code = Integer.parseInt(tokens[i]);
            if (code < 0 || code >= 128) {
                throw new IllegalArgumentException("Invalid ASCII code");
            }
            columns[i % 3][code]++;
        }

        int total = 0;
        for (int[] column : columns) {
            total += columnSum(column);
        }
        System.out.println(total);
    }
}
