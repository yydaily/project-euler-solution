#include <array>
#include <cctype>
#include <fstream>
#include <iostream>
#include <string_view>

using Counts = std::array<int, 128>;

bool allowed(int c) {
    constexpr std::string_view punctuation = " ,.()[]?!;:-+*/'\"";
    return std::isalnum(c) || punctuation.find(static_cast<char>(c)) != std::string_view::npos;
}

// Each column uses one key letter. Require a unique match for this text.
int columnSum(const Counts& counts) {
    int result = -1;
    for (int key = 'a'; key <= 'z'; ++key) {
        int sum = 0;
        bool valid = true;
        for (int code = 0; code < 128; ++code) {
            if (!counts[code])
                continue;
            int plain = code ^ key;
            if (!allowed(plain)) {
                valid = false;
                break;
            }
            sum += counts[code] * plain;
        }
        if (valid) {
            if (result != -1)
                return -1;
            result = sum;
        }
    }
    return result;
}

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/59/in");
    if (!input) {
        std::cerr << "Cannot open in or code/59/in\n";
        return 1;
    }

    std::array<Counts, 3> columns{};
    int index = 0, code;
    while (input >> code) {
        if (code < 0 || code >= 128)
            return 1;
        ++columns[index++ % 3][code];
        if (input.peek() == ',')
            input.get();
    }
    if (!input.eof() || input.bad())
        return 1;

    int total = 0;
    for (const auto& column : columns) {
        int sum = columnSum(column);
        if (sum < 0) {
            std::cerr << "Expected one matching key letter per column\n";
            return 1;
        }
        total += sum;
    }
    std::cout << total << '\n';
}
