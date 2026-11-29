export interface FontLicenseEntry {
  id: string
  name: string
  usage: string
  copyright: string
  licenseName: string
  summary: string
  licenseText: string
  officialSource: string
  licenseSource: string
  mirrorNote: string
}

const harmonyLicenseText = `License Notice
Copyright 2021 Huawei Device Co., Ltd.
HarmonyOS Sans Fonts Software is licensed under HarmonyOS Sans Fonts License Agreement.

--------------------------------------------------------------------------------
HarmonyOS Sans Fonts License Agreement

THIS HARMONYOS SANS FONTS LICENSE AGREEMENT ("AGREEMENT") IS A LEGAL AGREEMENT BETWEEN YOU (EITHER A SINGLE INDIVIDUAL, OR SINGLE LEGAL ENTITY) AND HUAWEI DEVICE CO., LTD. ("LICENSOR") FOR THE USE OF THE HARMONYOS SANS FONTS ACCOMPANYING THIS AGREEMENT. BY DOWNLOADING, COPYING OR OTHERWISE USING HARMONYOS SANS FONTS YOU INDICATE THAT YOU AGREE TO BE BOUND BY ALL OF THE TERMS OF THIS AGREEMENT. IF YOU DO NOT AGREE TO THE TERMS OF THIS AGREEMENT, YOU MAY NOT DOWNLOAD, COPY OR OTHERWISE USE THE HARMONYOS SANS FONTS, AND YOU SHALL PROMPTLY DESTROY AND DELETE ALL THE HARMONYOS SANS FONTS.

1. Definition

"HarmonyOS Sans Fonts" shall mean the collection of fonts software components provided by Licensor under this Agreement and clearly marked as "HarmonyOS Sans".

"YOU" shall mean an individual or legal entity exercising permissions granted by this Agreement.

2. GRANT OF LICENSE

Subject to the terms and conditions of this Agreement, Licensor hereby grant YOU a non-transferable, non-exclusive, royalty-free, revocable, worldwide copyright license to use, copy, merge, embed, bundle, redistribute and/or sell unmodified copies of HarmonyOS Sans Fonts with any software except for fonts software, subject to the following conditions:

1) YOU shall make a prominent notice in the software to state that HarmonyOS Sans Fonts are used.
2) YOU may not make any modifications to HarmonyOS Sans Fonts or any of their individual components.
3) Neither HarmonyOS Sans Fonts nor any of their individual components may be redistributed or sold in a stand-alone base. This limitation does not apply to any work created by using HarmonyOS Sans Fonts. You can freely distribute or sell your work, such as materials, logos, application software etc. created by using HarmonyOS Sans Fonts.
4) YOU shall retain the copyright notice and this Agreement in any copies of HarmonyOS Sans Fonts.

3. Termination

This Agreement will be automatically terminated if YOU breach any of this Agreement.

4. NO WARRANTY

YOU AGREE THAT THE HARMONYOS SANS FONTS ARE PROVIDED BY LICENSOR ON AN "AS IS" BASIS. LICENSOR MAKES NO WARRANTY, EXPRESSED OR IMPLIED OR STATUTORY, WITH RESPECT TO THE HARMONYOS SANS FONTS, INCLUDING WITHOUT LIMITATION ANY IMPLIED WARRANTIES OF MERCHANTABILITY, SATISFACTORY QUALITY, FITNESS FOR A PARTICULAR PURPOSE AND NON-INFRINGEMENT.

5. NO LIABILITY

IN NO EVENT SHALL LICENSOR BE LIABLE FOR ANY DIRECT, INDIRECT, SPECIAL, INCIDENTAL OR CONSEQUENTIAL DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE HARMONYOS SANS FONTS OR THE USE OR INABILITY TO USE THE HARMONYOS SANS FONTS OR FROM OTHER DEALINGS IN THE HARMONYOS SANS FONTS.`

const douyinLicenseText = `Copyright (c) Beijing Founder Electronics Co.,Ltd. 北京北大方正电子有限公司

This Font Software is licensed under the SIL Open Font License, Version 1.1.
This license is copied below, and is also available with a FAQ at:
https://openfontlicense.org

--------------------------------------------------------------------------------
SIL OPEN FONT LICENSE Version 1.1 - 26 February 2007
--------------------------------------------------------------------------------

PREAMBLE

The goals of the Open Font License (OFL) are to stimulate worldwide development of collaborative font projects, to support the font creation efforts of academic and linguistic communities, and to provide a free and open framework in which fonts may be shared and improved in partnership with others.

The OFL allows the licensed fonts to be used, studied, modified and redistributed freely as long as they are not sold by themselves. The fonts, including any derivative works, can be bundled, embedded, redistributed and/or sold with any software provided that any reserved names are not used by derivative works. The fonts and derivatives, however, cannot be released under any other type of license. The requirement for fonts to remain under this license does not apply to any document created using the fonts or their derivatives.

DEFINITIONS

"Font Software" refers to the set of files released by the Copyright Holder(s) under this license and clearly marked as such. This may include source files, build scripts and documentation.

"Reserved Font Name" refers to any names specified as such after the copyright statement(s).

"Original Version" refers to the collection of Font Software components as distributed by the Copyright Holder(s).

"Modified Version" refers to any derivative made by adding to, deleting, or substituting – in part or in whole – any of the components of the Original Version, by changing formats or by porting the Font Software to a new environment.

"Author" refers to any designer, engineer, programmer, technical writer or other person who contributed to the Font Software.

PERMISSION & CONDITIONS

Permission is hereby granted, free of charge, to any person obtaining a copy of the Font Software, to use, study, copy, merge, embed, modify, redistribute, and sell modified and unmodified copies of the Font Software, subject to the following conditions:

1. Neither the Font Software nor any of its individual components, in Original or Modified Versions, may be sold by itself.

2. Original or Modified Versions of the Font Software may be bundled, redistributed and/or sold with any software, provided that each copy contains the above copyright notice and this license. These can be included either as stand-alone text files, human-readable headers or in the appropriate machine-readable metadata fields within text or binary files as long as those fields can be easily viewed by the user.

3. No Modified Version of the Font Software may use the Reserved Font Name(s) unless explicit written permission is granted by the corresponding Copyright Holder. This restriction only applies to the primary font name as presented to the users.

4. The name(s) of the Copyright Holder(s) or the Author(s) of the Font Software shall not be used to promote, endorse or advertise any Modified Version, except to acknowledge the contribution(s) of the Copyright Holder(s) and the Author(s) or with their explicit written permission.

5. The Font Software, modified or unmodified, in part or in whole, must be distributed entirely under this license, and must not be distributed under any other license. The requirement for fonts to remain under this license does not apply to any document created using the Font Software.

TERMINATION

This license becomes null and void if any of the above conditions are not met.

DISCLAIMER

THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT OF COPYRIGHT, PATENT, TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL THE COPYRIGHT HOLDER BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, INCLUDING ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM OTHER DEALINGS IN THE FONT SOFTWARE.`

export const fontLicenseEntries: FontLicenseEntry[] = [
  {
    id: 'harmonyos-sans',
    name: 'HarmonyOS Sans SC',
    usage: '网站正文与界面文字',
    copyright: 'Copyright 2021 Huawei Device Co., Ltd. All Rights Reserved.',
    licenseName: 'HarmonyOS Sans Fonts License Agreement',
    summary: '华为终端有限公司发布，可免费商用并嵌入软件；许可要求显著声明使用了该字体、保留版权与协议，且不得修改字体或独立再分发字体文件。',
    licenseText: harmonyLicenseText,
    officialSource: 'https://developer.huawei.com/consumer/cn/design/resource',
    licenseSource: 'https://gitcode.com/openharmony/global_system_resources/blob/master/LICENSE_Fonts',
    mirrorNote: '当前站点字体文件由第三方镜像 cdn.xrbk.cn 提供，非官方源。镜像仅用于分发，不改变字体版权与许可义务；使用鸿蒙字体前应确认当前 WOFF2 分包属于许可允许的未修改副本或已取得额外授权。',
  },
  {
    id: 'douyin-sans',
    name: 'Douyin Sans Bold（抖音美好体）',
    usage: '网站标题文字',
    copyright: 'Copyright (c) Beijing Founder Electronics Co.,Ltd. 北京北大方正电子有限公司',
    licenseName: 'SIL Open Font License 1.1',
    summary: '抖音体验设计中心与方正字库联合设计，按 SIL OFL 1.1 发布；允许商用、嵌入、修改和再分发，但须保留版权与协议，衍生版本不得使用保留字体名称。',
    licenseText: douyinLicenseText,
    officialSource: 'https://mp.weixin.qq.com/s/_Q_V3vR1nXJfM__GLYY4ZQ',
    licenseSource: 'https://openfontlicense.org/open-font-license-official-text/',
    mirrorNote: '当前站点字体文件由第三方镜像 cdn.xrbk.cn 提供，非官方源。镜像仅用于分发，不改变字体版权与许可义务。',
  },
]
