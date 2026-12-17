import java.io.BufferedReader;
import java.io.IOException;
import java.math.BigInteger;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;

class Solver {
    static boolean special(int[] a) {
        Arrays.sort(a);
        int small = a[0], large = 0;
        for (int k = 1; 2 * k < a.length; k++) {
            small += a[k];
            large += a[a.length - k];
            if (small <= large)
                return false;
        }

        BigInteger sums = BigInteger.ONE;
        for (int x : a) {
            BigInteger shifted = sums.shiftLeft(x);
            if (sums.and(shifted).signum() != 0)
                return false;
            sums = sums.or(shifted);
        }
        return true;
    }

    public static void main(String[] args) throws IOException {
        Path input = Path.of("in");
        if (!Files.exists(input))
            input = Path.of("code/105/in");
        int answer = 0;
        try (BufferedReader reader = Files.newBufferedReader(input)) {
            String row;
            while ((row = reader.readLine()) != null) {
                if (row.isBlank())
                    continue;
                int[] a = Arrays.stream(row.split(",")).mapToInt(Integer::parseInt).toArray();
                if (special(a))
                    answer += Arrays.stream(a).sum();
            }
        }
        System.out.println(answer);
    }
}
