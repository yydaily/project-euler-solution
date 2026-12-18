import java.util.ArrayList;
import java.util.List;
import java.util.StringJoiner;

class Solver {
    public static void main(String[] args) {
        int p = 123456789, q = 987654321;
        List<Integer> lengths = new ArrayList<>();
        // Undo each maximal run of equal bits, from right to left.
        while (q > 0) {
            if (p > q) {
                int zeros = (p - 1) / q;
                lengths.add(zeros);
                p -= zeros * q;
            } else {
                lengths.add(q / p);
                q %= p;
            }
        }
        StringJoiner answer = new StringJoiner(",");
        for (int i = lengths.size() - 1; i >= 0; --i) {
            answer.add(lengths.get(i).toString());
        }
        System.out.println(answer);
    }
}
