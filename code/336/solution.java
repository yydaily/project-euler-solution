import java.util.ArrayList;
import java.util.Collections;

class Solver {
    static String maximix(int size, int rank) {
        String letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
        ArrayList<String> arrangements = new ArrayList<>();
        arrangements.add(new StringBuilder(letters.substring(size - 2, size)).reverse().toString());
        for (int car = size - 3; car >= 0; --car) {
            if (car == 0) {
                // The last suffix reversal leaves the first letter untouched.
                int[] counts = new int[26];
                for (String tail : arrangements) counts[tail.charAt(tail.length() - 1) - 'A'] += size - 2;
                int first = 0;
                while (rank > counts[first]) rank -= counts[first++];
                char wanted = letters.charAt(first);
                arrangements.removeIf(s -> s.charAt(s.length() - 1) != wanted);
            }
            ArrayList<String> next = new ArrayList<>();
            for (String tail : arrangements) {
                // Undo the full reversal, then a proper suffix reversal.
                String rev = new StringBuilder(tail).reverse().append(letters.charAt(car)).toString();
                for (int i = 1; i + 1 < rev.length(); ++i) {
                    next.add(rev.substring(0, i) + new StringBuilder(rev.substring(i)).reverse());
                }
            }
            arrangements = next;
        }
        Collections.sort(arrangements);
        return arrangements.get(rank - 1);
    }

    public static void main(String[] args) {
        System.out.println(maximix(11, 2011));
    }
}
