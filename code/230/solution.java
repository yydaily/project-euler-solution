import java.util.ArrayList;
import java.util.List;

class Solver {
    static final String A = "1415926535897932384626433832795028841971693993751058209749445923078164062862089986280348253421170679";
    static final String B = "8214808651328230664709384460955058223172535940812848111745028410270193852110555964462294895493038196";

    static char digit(long position, List<Long> lengths) {
        int term = 0;
        while (lengths.get(term) < position) ++term;
        while (term >= 2) {
            // Positions are one-based, including the last digit of the left word.
            long left = lengths.get(term - 2);
            if (position <= left) {
                term -= 2;
            } else {
                position -= left;
                --term;
            }
        }
        return (term == 0 ? A : B).charAt((int) position - 1);
    }

    public static void main(String[] args) {
        long[] positions = new long[18];
        long power = 1;
        for (int n = 0; n < positions.length; ++n) {
            positions[n] = (127 + 19 * n) * power;
            power *= 7;
        }
        List<Long> lengths = new ArrayList<>();
        lengths.add((long) A.length());
        lengths.add((long) B.length());
        while (lengths.get(lengths.size() - 1) < positions[positions.length - 1]) {
            int n = lengths.size();
            lengths.add(lengths.get(n - 2) + lengths.get(n - 1));
        }
        StringBuilder result = new StringBuilder();
        for (int n = positions.length - 1; n >= 0; --n) result.append(digit(positions[n], lengths));
        System.out.println(result);
    }
}
