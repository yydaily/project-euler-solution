#include <array>
#include <fstream>
#include <iostream>
#include <string>

int savings(const std::string& roman) {
    static const std::string symbols = "IVXLCDM";
    constexpr std::array<int, 7> values = {1, 5, 10, 50, 100, 500, 1000};
    constexpr int lengths[] = {0, 1, 2, 3, 2, 1, 2, 3, 4, 2};

    int number = 0, right = 0;
    for (auto it = roman.rbegin(); it != roman.rend(); ++it) {
        int value = values.at(symbols.find(*it));
        number += value < right ? -value : value;
        right = value;
    }
    int shortest = number / 1000;
    for (int place = 1; place <= 100; place *= 10)
        shortest += lengths[number / place % 10];
    return static_cast<int>(roman.size()) - shortest;
}

int main(int argc, char** argv) {
    std::ifstream file("in");
    if (!file)
        file.open("code/89/in");
    // Pass "-" to read a different list from standard input.
    std::istream& input = (argc > 1 && std::string(argv[1]) == "-") ? std::cin : file;
    if (!input)
        return 1;
    int total = 0;
    std::string roman;
    while (input >> roman)
        total += savings(roman);
    std::cout << total << '\n';
}
