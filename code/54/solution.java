import java.io.BufferedReader;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Arrays;

class Solver {
    // Category followed by ranks in tie-breaking order.
    static int[] score(String[] cards, int start) {
        int[] counts = new int[15];
        boolean flush = true;
        for (int i = start; i < start + 5; i++) {
            counts["23456789TJQKA".indexOf(cards[i].charAt(0)) + 2]++;
            flush &= cards[i].charAt(1) == cards[start].charAt(1);
        }

        // Larger groups come first. Break equal group sizes by descending rank.
        int[] key = new int[6];
        int groups = 0;
        for (int size = 4; size >= 1; size--) {
            for (int rank = 14; rank >= 2; rank--) {
                if (counts[rank] == size) {
                    key[++groups] = rank;
                }
            }
        }

        if (groups == 5 && key[1] == 14 && key[2] == 5) {
            key = new int[]{0, 5, 4, 3, 2, 1};  // Ace-low straight
        }
        boolean straight = groups == 5 && key[1] - key[5] == 4;
        int first = counts[key[1]], second = counts[key[2]];
        if (straight && flush) {
            key[0] = 8;
        } else if (first == 4) {
            key[0] = 7;
        } else if (first == 3 && second == 2) {
            key[0] = 6;
        } else if (flush) {
            key[0] = 5;
        } else if (straight) {
            key[0] = 4;
        } else if (first == 3) {
            key[0] = 3;
        } else if (first == 2) {
            key[0] = second == 2 ? 2 : 1;
        }
        return key;
    }

    public static void main(String[] args) throws IOException {
        Path path = Path.of("in");
        if (!Files.exists(path)) {
            path = Path.of("code/54/in");
        }
        int wins = 0;
        try (BufferedReader input = Files.newBufferedReader(path)) {
            String line;
            while ((line = input.readLine()) != null) {
                String[] cards = line.trim().split("\\s+");
                if (Arrays.compare(score(cards, 0), score(cards, 5)) > 0) {
                    wins++;
                }
            }
        }
        System.out.println(wins);
    }
}
