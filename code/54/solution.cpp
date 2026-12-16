#include <array>
#include <fstream>
#include <iostream>
#include <string>
#include <string_view>

// Category followed by ranks in tie-breaking order.
std::array<int, 6> score(const std::string* hand) {
    constexpr std::string_view ranks = "23456789TJQKA";
    int counts[15]{};
    bool flush = true;
    for (int i = 0; i < 5; ++i) {
        ++counts[ranks.find(hand[i][0]) + 2];
        flush = flush && hand[i][1] == hand[0][1];
    }

    // Larger groups come first. Break equal group sizes by descending rank.
    std::array<int, 6> key{};
    int groups = 0;
    for (int size = 4; size >= 1; --size)
        for (int rank = 14; rank >= 2; --rank)
            if (counts[rank] == size)
                key[++groups] = rank;

    if (groups == 5 && key[1] == 14 && key[2] == 5)
        key = {0, 5, 4, 3, 2, 1};  // Ace-low straight
    bool straight = groups == 5 && key[1] - key[5] == 4;
    int first = counts[key[1]], second = counts[key[2]];
    if (straight && flush)
        key[0] = 8;
    else if (first == 4)
        key[0] = 7;
    else if (first == 3 && second == 2)
        key[0] = 6;
    else if (flush)
        key[0] = 5;
    else if (straight)
        key[0] = 4;
    else if (first == 3)
        key[0] = 3;
    else if (first == 2)
        key[0] = second == 2 ? 2 : 1;
    return key;
}

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/54/in");
    if (!input) {
        std::cerr << "Cannot open in or code/54/in\n";
        return 1;
    }

    int wins = 0;
    std::array<std::string, 10> cards;
    while (input >> cards[0]) {
        for (int i = 1; i < 10; ++i)
            if (!(input >> cards[i]))
                return 1;
        if (score(cards.data()) > score(cards.data() + 5))
            ++wins;
    }
    if (input.bad())
        return 1;
    std::cout << wins << '\n';
}
