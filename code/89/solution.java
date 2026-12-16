import java.io.BufferedReader;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;

class Solver {
    private static final int[] VALUES = {1, 5, 10, 50, 100, 500, 1000};
    private static final int[] LENGTHS = {0, 1, 2, 3, 2, 1, 2, 3, 4, 2};

    private static int savings(String roman) {
        int number = 0, right = 0;
        for (int i = roman.length() - 1; i >= 0; i--) {
            int value = VALUES["IVXLCDM".indexOf(roman.charAt(i))];
            number += value < right ? -value : value;
            right = value;
        }
        int shortest = number / 1000;
        for (int place = 1; place <= 100; place *= 10)
            shortest += LENGTHS[number / place % 10];
        return roman.length() - shortest;
    }

    public static void main(String[] args) throws IOException {
        Path path = Path.of("in");
        if (!Files.exists(path))
            path = Path.of("code/89/in");
        try (BufferedReader input = Files.newBufferedReader(path)) {
            int total = 0;
            String roman;
            while ((roman = input.readLine()) != null)
                total += savings(roman);
            System.out.println(total);
        }
    }
}
